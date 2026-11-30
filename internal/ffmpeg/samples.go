package ffmpeg

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"metarr/internal/abstractions"
	"metarr/internal/domain/consts"
	"metarr/internal/domain/keys"
	"metarr/internal/domain/logger"
	"metarr/internal/ffprobe"
	"metarr/internal/models"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedmodels"
)

// sampleOutputName is what a sample's command builder is made to write, which only sets the container it encodes for.
const sampleOutputName = "sample" + sharedconsts.ExtMKV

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

	// The encoder and its args, then the filter.
	encodeArgs := b.setFormatFlags()
	if b.videoFilter != "" {
		encodeArgs = append(encodeArgs, consts.FFmpegFilter, b.videoFilter)
	}
	return samplesSaveEnough(ctx, fd.OriginalVideoPath, sharedconsts.Video, desiredVCodec, "0:V:0", inputArgs, encodeArgs)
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
	return samplesSaveEnough(ctx, fd.OriginalVideoPath, sharedconsts.Audio, desiredACodec, "0:a", nil, b.setFormatFlags())
}

// samplesSaveEnough reports whether samples of the streams mapSpec picks come out at least the minimum saving smaller encoded than copied.
func samplesSaveEnough(ctx context.Context, inputFile string, stream sharedconsts.MediaType, codec, mapSpec string, inputArgs, encodeArgs []string) (bool, error) {
	windows := sampleWindows(time.Duration(ffprobe.ProbeDurationUS(inputFile)) * time.Microsecond)
	if len(windows) == 0 {
		logger.Pl.W("Not encoding the %s of %q to %s, as samples can't be taken without its duration", stream, inputFile, codec)
		return false, nil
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
	for _, w := range windows {
		var part []string
		if w.length > 0 {
			part = []string{"-ss", strconv.FormatFloat(w.start.Seconds(), 'f', 3, 64), "-t", strconv.FormatFloat(w.length.Seconds(), 'f', 3, 64)}
		}
		if out, err := runSample(ctx, slices.Concat(consts.FFmpegGeneratePTS, part, []string{"-i", inputFile, "-map", mapSpec, "-c", "copy", copied}), inputFile); err != nil {
			if ctx.Err() != nil {
				return false, ctx.Err()
			}
			logger.Pl.W("Not encoding the %s of %q to %s, as a sample of it couldn't be taken: %s", stream, inputFile, codec, cmp.Or(ffmpegFailure(out), err.Error()))
			return false, nil
		}
		if out, err := runSample(ctx, slices.Concat(inputArgs, consts.FFmpegGeneratePTS, []string{"-i", copied, "-map", mapSpec}, encodeArgs, []string{encoded}), inputFile); err != nil {
			if ctx.Err() != nil {
				return false, ctx.Err()
			}
			return false, fmt.Errorf("a sample of the %s of %q failed to encode to %s: %w: %s", stream, inputFile, codec, err, cmp.Or(ffmpegFailure(out), "FFmpeg gave no reason"))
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
		logger.Pl.W("Not encoding the %s of %q to %s, as its samples came out empty", stream, inputFile, codec)
		return false, nil
	}

	// The encoded samples must be at most (100 - minimum saving)% of the copied ones.
	limit := 100 - int64(abstractions.GetInt(keys.TranscodeMinSaving))
	percent := float64(encodedSize) * 100 / float64(copiedSize)
	if encodedSize*100 > copiedSize*limit {
		logger.Pl.I("Not encoding the %s of %q to %s: its samples came out at %.0f%% of their size, and must be %d%% or less", stream, inputFile, codec, percent, limit)
		return false, nil
	}
	logger.Pl.I("Encoding the %s of %q to %s: its samples came out at %.0f%% of their size, within the %d%% needed", stream, inputFile, codec, percent, limit)
	return true, nil
}

// runSample runs FFmpeg on a sample, logging its command, and returns its output if it fails.
func runSample(ctx context.Context, args []string, inputFile string) (string, error) {
	command := exec.CommandContext(ctx, sharedconsts.ProgramFFmpeg, append([]string{"-y", "-nostats", "-loglevel", "level+error"}, args...)...)
	logger.Pl.I("FFmpeg sample command for %q:\n\n%v\n", inputFile, command.String())
	out, err := command.CombinedOutput()
	return string(out), err
}
