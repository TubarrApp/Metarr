package cfg

import (
	"fmt"
	"metarr/internal/domain/keys"
	"metarr/internal/domain/logger"
	"os"

	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/spf13/viper"
)

// initFilesDirs initializes user flag settings for input files and directories.
func initFilesDirs() error {
	// Paths are taken whole (not split on commas, which file names can hold), so repeat a flag for each one.
	// Batch.
	rootCmd.PersistentFlags().StringArrayP(keys.BatchPairsInput, "b", nil, "Pair of video and JSON files/directories (e.g. '/videodir:/metadir'). Repeat the flag for each pair.")
	if err := viper.BindPFlag(keys.BatchPairsInput, rootCmd.PersistentFlags().Lookup(keys.BatchPairsInput)); err != nil {
		return err
	}

	// Videos.
	rootCmd.PersistentFlags().StringArrayP(keys.VideoDirs, "v", nil, "A directory containing videos. Repeat the flag for each one.")
	if err := viper.BindPFlag(keys.VideoDirs, rootCmd.PersistentFlags().Lookup(keys.VideoDirs)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringArrayP(keys.VideoFiles, "V", nil, "A video file. Repeat the flag for each one.")
	if err := viper.BindPFlag(keys.VideoFiles, rootCmd.PersistentFlags().Lookup(keys.VideoFiles)); err != nil {
		return err
	}

	// Metafiles.
	rootCmd.PersistentFlags().StringArrayP(keys.MetaDirs, "m", nil, "A directory containing metadata files. Repeat the flag for each one.")
	if err := viper.BindPFlag(keys.MetaDirs, rootCmd.PersistentFlags().Lookup(keys.MetaDirs)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringArrayP(keys.MetaFiles, "M", nil, "A metadata file. Repeat the flag for each one.")
	if err := viper.BindPFlag(keys.MetaFiles, rootCmd.PersistentFlags().Lookup(keys.MetaFiles)); err != nil {
		return err
	}
	return nil
}

// initResourceRelated initializes user flag settings for parameters related to system hardware.
func initResourceRelated() error {
	// Concurrency limit.
	rootCmd.PersistentFlags().IntP(keys.Concurrency, "l", 5, "Max concurrency limit")
	if err := viper.BindPFlag(keys.Concurrency, rootCmd.PersistentFlags().Lookup(keys.Concurrency)); err != nil {
		return err
	}

	// CPU usage.
	rootCmd.PersistentFlags().Float64P(keys.MaxCPU, "c", 101.0, "Max CPU usage %")
	if err := viper.BindPFlag(keys.MaxCPU, rootCmd.PersistentFlags().Lookup(keys.MaxCPU)); err != nil {
		return err
	}

	// Min memory.
	rootCmd.PersistentFlags().String(keys.MinFreeMemInput, "0", "Minimum free RAM to start process")
	if err := viper.BindPFlag(keys.MinFreeMemInput, rootCmd.PersistentFlags().Lookup(keys.MinFreeMemInput)); err != nil {
		return err
	}
	return nil
}

// initAllFileTransformers initializes user flag settings for transformations applying to all files.
func initAllFileTransformers() error {
	// Prefix files with date tag.
	rootCmd.PersistentFlags().StringArray(keys.FilenameOpsInput, nil, "Filename operation for renaming files (e.g. 'prefix:[CATEGORY] ' or 'date-tag:prefix:ymd'). Repeat the flag for each operation.")
	if err := viper.BindPFlag(keys.FilenameOpsInput, rootCmd.PersistentFlags().Lookup(keys.FilenameOpsInput)); err != nil {
		return err
	}

	// Rename convention.
	rootCmd.PersistentFlags().StringP(keys.RenameStyle, "r", "skip", "Rename flag (spaces, underscores, fixes-only, or skip)")
	if err := viper.BindPFlag(keys.RenameStyle, rootCmd.PersistentFlags().Lookup(keys.RenameStyle)); err != nil {
		return err
	}

	// Backup files by renaming original files.
	rootCmd.PersistentFlags().BoolP(keys.NoFileOverwrite, "n", false, "Renames the original files to avoid overwriting")
	if err := viper.BindPFlag(keys.NoFileOverwrite, rootCmd.PersistentFlags().Lookup(keys.NoFileOverwrite)); err != nil {
		return err
	}

	// Delete the original video once a new one is written from it.
	rootCmd.PersistentFlags().Bool(keys.PurgeOriginalVideo, false, "Delete the original video once a new one is written from it (kept by default, renamed as a backup only if the new video ends up with its path)")
	if err := viper.BindPFlag(keys.PurgeOriginalVideo, rootCmd.PersistentFlags().Lookup(keys.PurgeOriginalVideo)); err != nil {
		return err
	}

	// Output directory (can be external).
	rootCmd.PersistentFlags().StringP(keys.OutputDirectory, "o", "", "Move files to given directory on program completion")
	if err := viper.BindPFlag(keys.OutputDirectory, rootCmd.PersistentFlags().Lookup(keys.OutputDirectory)); err != nil {
		return err
	}
	return nil
}

// initMetaTransformers initializes user flag settings for manipulation of metadata.
func initMetaTransformers() error {
	// Metadata transformations
	rootCmd.PersistentFlags().StringArray(keys.FilteredFilenameOpsInput, nil, "Filename operation applied only when its filters all match (filter&&filter||operation&&operation) - e.g. 'title:contains:cat||prefix:[CAT VIDEOS] ' or 'title:contains:cat&&duration:more-than:3600||prefix:[LONG CAT VIDEOS] '. Repeat the flag for each operation.")
	if err := viper.BindPFlag(keys.FilteredFilenameOpsInput, rootCmd.PersistentFlags().Lookup(keys.FilteredFilenameOpsInput)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringArray(keys.FilteredMetaOpsInput, nil, "Metadata operation applied only when its filters all match (filter&&filter||operation&&operation) - e.g. 'title:contains:cat||title:prefix:[CAT VIDEOS] ' or 'title:contains:cat&&duration:more-than:3600||title:prefix:[LONG CAT VIDEOS] '. Repeat the flag for each operation.")
	if err := viper.BindPFlag(keys.FilteredMetaOpsInput, rootCmd.PersistentFlags().Lookup(keys.FilteredMetaOpsInput)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringArray(keys.MetaOpsInput, nil, "Metadata operation (field:operation:value) - e.g. 'title:set:New Title'. Repeat the flag for each operation.")
	if err := viper.BindPFlag(keys.MetaOpsInput, rootCmd.PersistentFlags().Lookup(keys.MetaOpsInput)); err != nil {
		return err
	}

	// Overwrite or preserve metafields
	rootCmd.PersistentFlags().Bool(keys.MOverwrite, false, "When adding new metadata fields, automatically overwrite existing fields with your new values")
	if err := viper.BindPFlag(keys.MOverwrite, rootCmd.PersistentFlags().Lookup(keys.MOverwrite)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().Bool(keys.MPreserve, false, "When adding new metadata fields, skip already existent fields")
	if err := viper.BindPFlag(keys.MPreserve, rootCmd.PersistentFlags().Lookup(keys.MPreserve)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().String(keys.MetaPurge, "", "Delete metadata files (e.g. .json, .nfo) after the video is successfully processed")
	if err := viper.BindPFlag(keys.MetaPurge, rootCmd.PersistentFlags().Lookup(keys.MetaPurge)); err != nil {
		return err
	}

	// Write a sidecar .nfo file alongside the final video.
	rootCmd.PersistentFlags().Bool(keys.WriteNFO, false, "Write a sidecar .nfo file (Kodi/Jellyfin format) next to the final video, named to match it.")
	if err := viper.BindPFlag(keys.WriteNFO, rootCmd.PersistentFlags().Lookup(keys.WriteNFO)); err != nil {
		return err
	}
	return nil
}

// initVideoTransformers initializes user flag settings for transformation of video files.
func initVideoTransformers() error {
	// Output extension type.
	rootCmd.PersistentFlags().StringP(keys.OutputFiletype, "e", "", "File extension to output files as (mp4 works best for most media servers)")
	if err := viper.BindPFlag(keys.OutputFiletype, rootCmd.PersistentFlags().Lookup(keys.OutputFiletype)); err != nil {
		return err
	}

	// GPU acceleration.
	rootCmd.PersistentFlags().String(keys.TranscodeGPU, "", "Use hardware for accelerated encoding/decoding")
	if err := viper.BindPFlag(keys.TranscodeGPU, rootCmd.PersistentFlags().Lookup(keys.TranscodeGPU)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().String(keys.TranscodeGPUNode, "", "GPU device node path (e.g., /dev/dri/renderD128 for VAAPI)")
	if err := viper.BindPFlag(keys.TranscodeGPUNode, rootCmd.PersistentFlags().Lookup(keys.TranscodeGPUNode)); err != nil {
		return err
	}

	// Codecs.
	rootCmd.PersistentFlags().StringSlice(keys.TranscodeVideoCodecInput, nil, "Video codec to encode to: one for every video, 'from:to' pairs, or pairs by resolution (e.g. 'hevc', 'vp9:av1', 'h264[1080+]:hevc', '[720+]:av1')")
	if err := viper.BindPFlag(keys.TranscodeVideoCodecInput, rootCmd.PersistentFlags().Lookup(keys.TranscodeVideoCodecInput)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringSlice(keys.TranscodeAudioCodecInput, nil, "Audio codec for encoding/decoding (e.g. 'aac', 'copy')")
	if err := viper.BindPFlag(keys.TranscodeAudioCodecInput, rootCmd.PersistentFlags().Lookup(keys.TranscodeAudioCodecInput)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringArray(keys.TranscodeVideoArgs, nil, "FFmpeg arguments used when encoding to a video codec, one codec per flag, or one codec and resolution (e.g. 'av1:-crf 35 -preset 6', 'av1[1440+]:-preset 8')")
	if err := viper.BindPFlag(keys.TranscodeVideoArgs, rootCmd.PersistentFlags().Lookup(keys.TranscodeVideoArgs)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringArray(keys.TranscodeAudioArgs, nil, "FFmpeg arguments used when encoding to an audio codec, one codec per flag (e.g. 'aac:-b:a 160k -ac 2')")
	if err := viper.BindPFlag(keys.TranscodeAudioArgs, rootCmd.PersistentFlags().Lookup(keys.TranscodeAudioArgs)); err != nil {
		return err
	}

	// Compression thresholds.
	rootCmd.PersistentFlags().StringArray(keys.VideoCompressionThresholds, nil, "Bitrates where a source video codec's compression levels change, one codec per flag, or one codec and resolution (e.g. 'h264:hc<2.5M,lc>5M', 'av1[2160]:lc>10M')")
	if err := viper.BindPFlag(keys.VideoCompressionThresholds, rootCmd.PersistentFlags().Lookup(keys.VideoCompressionThresholds)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringArray(keys.AudioCompressionThresholds, nil, "Bitrates where a source audio codec's compression levels change, one codec per flag (e.g. 'aac:hc<96k,lc>192k')")
	if err := viper.BindPFlag(keys.AudioCompressionThresholds, rootCmd.PersistentFlags().Lookup(keys.AudioCompressionThresholds)); err != nil {
		return err
	}

	// Minimum saving for codec entries ending in "?".
	rootCmd.PersistentFlags().Int(keys.TranscodeMinSaving, sharedconsts.TranscodeMinSaving, "Percent smaller the samples of a codec entry ending in '?' must come out for it to encode (0-99)")
	if err := viper.BindPFlag(keys.TranscodeMinSaving, rootCmd.PersistentFlags().Lookup(keys.TranscodeMinSaving)); err != nil {
		return err
	}
	rootCmd.PersistentFlags().Float64(keys.TranscodeMinVMAF, 0, "Lowest VMAF score every video sample of a codec entry ending in '?' must have for it to encode (0-100, 0 for no check)")
	if err := viper.BindPFlag(keys.TranscodeMinVMAF, rootCmd.PersistentFlags().Lookup(keys.TranscodeMinVMAF)); err != nil {
		return err
	}
	rootCmd.PersistentFlags().Float64(keys.TranscodeMinAvgVMAF, 0, "Lowest VMAF score the video samples of a codec entry ending in '?' must average for it to encode (0-100, 0 for no check)")
	if err := viper.BindPFlag(keys.TranscodeMinAvgVMAF, rootCmd.PersistentFlags().Lookup(keys.TranscodeMinAvgVMAF)); err != nil {
		return err
	}

	// Manual additional FFmpeg arguments.
	rootCmd.PersistentFlags().String(keys.ExtraFFmpegArgs, "", "Extra FFmpeg arguments added to every FFmpeg command (e.g. '-movflags +faststart')")
	if err := viper.BindPFlag(keys.ExtraFFmpegArgs, rootCmd.PersistentFlags().Lookup(keys.ExtraFFmpegArgs)); err != nil {
		return err
	}

	// Thumbnail handling.
	rootCmd.PersistentFlags().Bool(keys.ForceWriteThumbnails, false, "Force FFmpeg if a thumbnail exists, even when all metadata matches")
	if err := viper.BindPFlag(keys.ForceWriteThumbnails, rootCmd.PersistentFlags().Lookup(keys.ForceWriteThumbnails)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().Bool(keys.StripThumbnails, false, "Strip thumbnails from a video")
	if err := viper.BindPFlag(keys.StripThumbnails, rootCmd.PersistentFlags().Lookup(keys.StripThumbnails)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().String(keys.Thumbnail, "", "Thumbnail to embed in place of the metadata's (an image file path or http(s) URL), always written")
	if err := viper.BindPFlag(keys.Thumbnail, rootCmd.PersistentFlags().Lookup(keys.Thumbnail)); err != nil {
		return err
	}

	return nil
}

// initFiltering initializes user flag settings for filtering files to work with.
func initFiltering() error {
	// Video file extensions to convert.
	rootCmd.PersistentFlags().StringSlice(keys.InputVideoExts, []string{"all"}, "File extensions to convert (all, or video extensions like mkv, mp4, webm)")
	if err := viper.BindPFlag(keys.InputVideoExts, rootCmd.PersistentFlags().Lookup(keys.InputVideoExts)); err != nil {
		return err
	}

	// Meta file extensions to convert.
	rootCmd.PersistentFlags().StringSlice(keys.InputMetaExts, []string{"all"}, "File extensions to convert (all, json, nfo)")
	if err := viper.BindPFlag(keys.InputMetaExts, rootCmd.PersistentFlags().Lookup(keys.InputMetaExts)); err != nil {
		return err
	}

	// Only convert files with these filters.
	rootCmd.PersistentFlags().StringSlice(keys.FilePrefixes, []string{""}, "Filters files to edit by prefixes")
	if err := viper.BindPFlag(keys.FilePrefixes, rootCmd.PersistentFlags().Lookup(keys.FilePrefixes)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringSlice(keys.FileSuffixes, []string{""}, "Filters files to edit by suffixes")
	if err := viper.BindPFlag(keys.FileSuffixes, rootCmd.PersistentFlags().Lookup(keys.FileSuffixes)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringSlice(keys.FileContains, []string{""}, "Filters files to edit by strings contained")
	if err := viper.BindPFlag(keys.FileContains, rootCmd.PersistentFlags().Lookup(keys.FileContains)); err != nil {
		return err
	}

	rootCmd.PersistentFlags().StringSlice(keys.FileOmits, []string{""}, "Filters files to edit by strings omitted")
	if err := viper.BindPFlag(keys.FileOmits, rootCmd.PersistentFlags().Lookup(keys.FileOmits)); err != nil {
		return err
	}
	return nil
}

// initProgramFunctions initializes user flag settings for miscellaneous program features such as debug level.
func initProgramFunctions() error {
	// Debugging level.
	rootCmd.PersistentFlags().Int(keys.DebugLevel, 0, "Level of debugging (0 - 5)")
	if err := viper.BindPFlag(keys.DebugLevel, rootCmd.PersistentFlags().Lookup(keys.DebugLevel)); err != nil {
		return err
	}

	// Skip videos, only alter metafiles.
	rootCmd.PersistentFlags().Bool(keys.SkipVideos, false, "Skips compiling/transcoding the videos and just edits the file names/JSON file fields")
	if err := viper.BindPFlag(keys.SkipVideos, rootCmd.PersistentFlags().Lookup(keys.SkipVideos)); err != nil {
		return err
	}

	// Output benchmarking files.
	rootCmd.PersistentFlags().Bool(keys.Benchmarking, false, "Benchmarks the program")
	if err := viper.BindPFlag(keys.Benchmarking, rootCmd.PersistentFlags().Lookup(keys.Benchmarking)); err != nil {
		return err
	}
	return nil
}

// initOrExit attempts to run the function and exits the program on failure.
func initOrExit(err error, failMsg string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", failMsg, err)
		os.Exit(1)
	}
}

// loadConfigFile loads in the preset configuration file.
func loadConfigFile(file string) error {
	logger.Pl.I("Using configuration file %q", file)
	viper.SetConfigFile(file)
	if err := viper.ReadInConfig(); err != nil {
		return err
	}

	return nil
}
