package ffmpeg

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"metarr/internal/domain/consts"
	"metarr/internal/domain/keys"
	"metarr/internal/domain/logger"
	"metarr/internal/ffprobe"
	"metarr/internal/models"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/TubarrApp/gocommon/abstractions"
	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedmodels"
)

// sampleOutputName is what a sample's command builder is made to write, which only sets the container it encodes for.
const sampleOutputName = "sample" + sharedconsts.ExtMKV

// libvmafInstalled reports whether FFmpeg has the libvmaf filter, checked once.
var libvmafInstalled = sync.OnceValue(func() bool {
	out, err := exec.Command(sharedconsts.ProgramFFmpeg, "-hide_banner", "-filters").Output()
	return err == nil && strings.Contains(string(out), " libvmaf ")
})

// sampleWindow is the part of a stream a sample takes, the whole stream if its length is 0.
type sampleWindow struct {
	start, length time.Duration
}

// sampleWindows returns the parts of a stream of the given duration to sample, none if the duration is unknown.
func sampleWindows(duration time.Duration) []sampleWindow {
	if duration <= 0 {
		return nil
	}
	count := min(max(int(math.Ceil(float64(duration)/float64(consts.SampleEvery))), 1), consts.MaxSamples)
	sampled := consts.SampleLength * time.Duration(count)
	if float64(sampled) >= float64(duration)*consts.WholeStreamShare {
		return []sampleWindow{{}}
	}

	gap := (duration - sampled) / time.Duration(count+1)
	windows := make([]sampleWindow, 0, count)
	for i := range count {
		windows = append(windows, sampleWindow{start: gap*time.Duration(i+1) + consts.SampleLength*time.Duration(i), length: consts.SampleLength})
	}
	return windows
}

// videoSamplesSaveEnough reports whether samples of fd's video, encoded to desiredVCodec as the full encode would be, save enough space.
func videoSamplesSaveEnough(ctx context.Context, fd *models.FileData, currentVCodec sharedmodels.FromCodec, desiredVCodec string, reencodeV bool) (bool, error) {
	b, err := newFfCommandBuilder(fd, sampleOutputName)
	if err != nil {
		return false, err
	}
	useHWDecode, err := b.setVideoEncoder(ctx, currentVCodec, desiredVCodec, reencodeV)
	if err != nil {
		return false, err
	}

	// Hardware decoding, and the device a GPU encoder runs on, go before the input as in the full encode.
	var inputArgs []string
	if useHWDecode {
		inputArgs = append(inputArgs, b.gpuAccelFlags...)
	}
	if len(b.gpuNode) != 0 && b.videoCodecGPU != nil {
		inputArgs = append(inputArgs, b.gpuNode...)
	}

	// The encoder and its args, then the filter. The -vf asked also runs on the copied samples when scoring their VMAF.
	encodeArgs := b.setFormatFlags()
	if b.videoFilter != "" {
		encodeArgs = append(encodeArgs, consts.FFmpegFilter, b.videoFilter)
	}
	referenceFilter := argsForResolution(videoEncoderArgs(desiredVCodec), currentVCodec.Resolution).VideoFilter
	return samplesSaveEnough(ctx, fd.OriginalVideoPath, sharedconsts.Video, desiredVCodec, "0:V:0", inputArgs, encodeArgs, referenceFilter)
}

// audioSamplesSaveEnough reports whether samples of fd's audio, encoded to desiredACodec, save enough space.
func audioSamplesSaveEnough(ctx context.Context, fd *models.FileData, currentACodec sharedmodels.FromCodec, desiredACodec string, reencodeA bool) (bool, error) {
	b, err := newFfCommandBuilder(fd, sampleOutputName)
	if err != nil {
		return false, err
	}
	if err := b.setAudioEncoder(ctx, currentACodec, desiredACodec, reencodeA); err != nil {
		return false, err
	}
	return samplesSaveEnough(ctx, fd.OriginalVideoPath, sharedconsts.Audio, desiredACodec, "0:a", nil, b.setFormatFlags(), "")
}

// samplesSaveEnough reports whether samples of the streams mapSpec picks save the minimum saving, and for video, reach the minimum VMAF in each and on average.
func samplesSaveEnough(ctx context.Context, inputFile string, stream sharedconsts.MediaType, codec, mapSpec string, inputArgs, encodeArgs []string, referenceFilter string) (bool, error) {
	windows := sampleWindows(time.Duration(ffprobe.ProbeDurationUS(inputFile)) * time.Microsecond)
	if len(windows) == 0 {
		logger.Pl.W("Not encoding the %s stream in %q to %s, as samples can't be taken without its duration", stream, inputFile, codec)
		return false, nil
	}

	// VMAF is only scored for video, when a minimum is set and FFmpeg can score it.
	var minVMAF, minAvgVMAF float64
	if stream == sharedconsts.Video {
		minVMAF = abstractions.GetFloat64(keys.TranscodeMinVMAF)
		minAvgVMAF = abstractions.GetFloat64(keys.TranscodeMinAvgVMAF)
	}
	if (minVMAF > 0 || minAvgVMAF > 0) && !libvmafInstalled() {
		logger.Pl.W("Skipping the VMAF checks on samples of %q, as FFmpeg has no libvmaf filter", inputFile)
		minVMAF = 0
		minAvgVMAF = 0
	}

	// Make a folder for the samples.
	dir, err := os.MkdirTemp("", "metarr-samples-")
	if err != nil {
		return false, fmt.Errorf("failed to make a folder for samples of %q: %w", inputFile, err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			logger.Pl.W("Could not remove samples folder %q: %v", dir, err)
		}
	}()
	copied := filepath.Join(dir, "copied"+sharedconsts.ExtMKV)
	encoded := filepath.Join(dir, "encoded"+sharedconsts.ExtMKV)

	// Copy each part, then encode the copy, so both hold the same frames.
	var copiedSize, encodedSize int64
	var vmafScores []float64
	for i, w := range windows {
		var part []string
		if w.length > 0 {
			part = []string{"-ss", strconv.FormatFloat(w.start.Seconds(), 'f', 3, 64), "-t", strconv.FormatFloat(w.length.Seconds(), 'f', 3, 64)}
		}
		if out, err := runSample(ctx, slices.Concat(consts.FFmpegGeneratePTS, part, []string{"-i", inputFile, "-map", mapSpec, "-c", "copy", copied}), inputFile); err != nil {
			if ctx.Err() != nil {
				return false, ctx.Err()
			}
			logger.Pl.W("Not encoding the %s stream in %q to %s, as a sample of it couldn't be taken: %s", stream, inputFile, codec, cmp.Or(ffmpegFailure(out), err.Error()))
			return false, nil
		}
		if out, err := runSample(ctx, slices.Concat(inputArgs, consts.FFmpegGeneratePTS, []string{"-i", copied, "-map", mapSpec}, encodeArgs, []string{encoded}), inputFile); err != nil {
			if ctx.Err() != nil {
				return false, ctx.Err()
			}
			return false, fmt.Errorf("a sample of the %s stream in %q failed to encode to %s: %w: %s", stream, inputFile, codec, err, cmp.Or(ffmpegFailure(out), "FFmpeg gave no reason"))
		}

		// Score the encode against the copy, stopping at the first sample under the minimum.
		if minVMAF > 0 || minAvgVMAF > 0 {
			score, err := sampleVMAF(ctx, encoded, copied, referenceFilter, inputFile)
			if err != nil {
				return false, err
			}
			if score < minVMAF {
				logger.Pl.I("Not encoding the %s stream in %q to %s: sample %d of %d scored a VMAF of %.2f (%g or more needed)", stream, inputFile, codec, i+1, len(windows), score, minVMAF)
				return false, nil
			}
			vmafScores = append(vmafScores, score)
		}

		// Add up their sizes.
		copiedInfo, err := os.Stat(copied)
		if err != nil {
			return false, err
		}
		encodedInfo, err := os.Stat(encoded)
		if err != nil {
			return false, err
		}
		copiedSize += copiedInfo.Size()
		encodedSize += encodedInfo.Size()
	}
	if copiedSize == 0 {
		logger.Pl.W("Not encoding the %s stream in %q to %s, as its samples came out empty", stream, inputFile, codec)
		return false, nil
	}

	// The encoded samples must be at most (100 - minimum saving)% of the copied ones.
	limit := 100 - int64(abstractions.GetInt(keys.TranscodeMinSaving))
	saves := encodedSize*100 <= copiedSize*limit
	result := fmt.Sprintf("its samples came out at %.2f%% of their size (%d%% or less needed)", float64(encodedSize)*100/float64(copiedSize), limit)

	// Each VMAF score already reached the minimum, so check their average and report them.
	if len(vmafScores) > 0 {
		var total float64
		for _, score := range vmafScores {
			total += score
		}
		average := total / float64(len(vmafScores))
		saves = saves && average >= minAvgVMAF
		if len(vmafScores) == 1 {
			result += fmt.Sprintf(" and scored a VMAF of %.2f", average)
		} else {
			result += fmt.Sprintf(" and scored a VMAF of %.2f to %.2f, averaging %.2f", slices.Min(vmafScores), slices.Max(vmafScores), average)
		}
		switch {
		case len(vmafScores) == 1:
			result += fmt.Sprintf(" (%g or more needed)", max(minVMAF, minAvgVMAF))
		case minVMAF > 0 && minAvgVMAF > 0:
			result += fmt.Sprintf(" (%g or more needed in each, %g or more on average)", minVMAF, minAvgVMAF)
		case minVMAF > 0:
			result += fmt.Sprintf(" (%g or more needed in each)", minVMAF)
		default:
			result += fmt.Sprintf(" (%g or more needed on average)", minAvgVMAF)
		}
	}
	if !saves {
		logger.Pl.I("Not encoding the %s stream in %q to %s: %s", stream, inputFile, codec, result)
		return false, nil
	}
	logger.Pl.I("Encoding the %s stream in %q to %s: %s", stream, inputFile, codec, result)
	return true, nil
}

// sampleVMAF returns the VMAF score of an encoded sample against the copy it was encoded from, with referenceFilter run on the copy.
func sampleVMAF(ctx context.Context, encoded, copied, referenceFilter, inputFile string) (float64, error) {
	width, height, _ := ffprobe.ProbeVideoFrame(ctx, encoded)
	if width <= 0 || height <= 0 {
		return 0, fmt.Errorf("couldn't read the size of a sample of %q to score its VMAF", inputFile)
	}
	model, width, height := vmafModel(width, height)

	// Both go in one pixel format and size, timed from 0.
	scale := fmt.Sprintf("scale=%d:%d:flags=bicubic,setpts=PTS-STARTPTS,settb=AVTB", width, height)
	if referenceFilter != "" {
		referenceFilter += ","
	}
	graph := fmt.Sprintf("[0:v]format=yuv420p10le,%s[dis];[1:v]format=yuv420p10le,%s%s[ref];[dis][ref]libvmaf=shortest=true:n_threads=%d:model=version=%s",
		scale, referenceFilter, scale, runtime.NumCPU(), model)

	// Both are read at one frame rate, so frame N is compared with frame N.
	args := []string{
		"-y", "-nostats", "-loglevel", "level+info",
		"-r", consts.VMAFFrameRate, "-i", encoded, "-r", consts.VMAFFrameRate, "-i", copied,
		"-filter_complex", graph, "-an", "-sn", "-dn", consts.FFmpegFormat, consts.FFmpegMuxerNull, os.DevNull,
	}
	command := exec.CommandContext(ctx, sharedconsts.ProgramFFmpeg, args...)
	logger.Pl.I("FFmpeg sample command for %q:\n\n%v\n", inputFile, command.String())
	out, err := command.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, fmt.Errorf("couldn't score the VMAF of a sample of %q: %w: %s", inputFile, err, cmp.Or(ffmpegFailure(string(out)), "FFmpeg gave no reason"))
	}

	// FFmpeg logs it as "VMAF score: 94.826380".
	for line := range strings.Lines(string(out)) {
		if _, score, found := strings.Cut(line, "VMAF score: "); found {
			return strconv.ParseFloat(strings.TrimSpace(score), 64)
		}
	}
	return 0, fmt.Errorf("FFmpeg gave no VMAF score for a sample of %q", inputFile)
}

// vmafModel returns the VMAF model for a video of the given size, and the size both samples are scaled to for it.
func vmafModel(width, height int) (model string, scaledWidth, scaledHeight int) {
	model, modelWidth, modelHeight := consts.VMAFModel, 1920, 1080
	if width > 2560 && height > 1440 {
		model, modelWidth, modelHeight = consts.VMAFModel4K, 3840, 2160
	}

	// A video under 90% of the model's size both ways is scaled up until one side fits it.
	if width*10 >= modelWidth*9 || height*10 >= modelHeight*9 {
		return model, width, height
	}
	if height*modelWidth > width*modelHeight {
		scaledWidth = width * modelHeight / height
		return model, scaledWidth + scaledWidth%2, modelHeight
	}
	scaledHeight = height * modelWidth / width
	return model, modelWidth, scaledHeight + scaledHeight%2
}

// runSample runs FFmpeg on a sample, logging its command, and returns its output if it fails.
func runSample(ctx context.Context, args []string, inputFile string) (string, error) {
	command := exec.CommandContext(ctx, sharedconsts.ProgramFFmpeg, append([]string{"-y", "-nostats", "-loglevel", "level+error"}, args...)...)
	logger.Pl.I("FFmpeg sample command for %q:\n\n%v\n", inputFile, command.String())
	out, err := command.CombinedOutput()
	return string(out), err
}
