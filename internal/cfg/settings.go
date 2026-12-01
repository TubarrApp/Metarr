package cfg

import (
	"fmt"
	"metarr/internal/domain/keys"
	"metarr/internal/parsing"
	"metarr/internal/validation"
	"os"
	"path/filepath"
	"strings"

	"github.com/TubarrApp/gocommon/sharedparsing"
	"github.com/TubarrApp/gocommon/sharedtemplates"
	"github.com/TubarrApp/gocommon/sharedvalidation"
	"github.com/spf13/viper"
)

// init sets the initial Viper settings.
func init() {
	// Env vars.
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer("_", "-")) // Convert "video_directory" to "video-directory"

	// Config file.
	rootCmd.PersistentFlags().String(keys.ConfigPath, "", "Specify a path to your preset configuration file")
	if err := viper.BindPFlag(keys.ConfigPath, rootCmd.PersistentFlags().Lookup(keys.ConfigPath)); err != nil {
		fmt.Fprintf(os.Stderr, "config file path setting failure: %v\n", err)
		os.Exit(1)
	}

	// Files and directories.
	initOrExit(initFilesDirs(),
		"files & dirs initialization failure")

	// System resource related.
	initOrExit(initResourceRelated(),
		"config resource element initialization failure")

	// Filtering.
	initOrExit(initFiltering(),
		"config filtering initialization failure")

	// All file transformations.
	initOrExit(initAllFileTransformers(),
		"config file transformer initialization failure")

	// Filename transformations.
	initOrExit(initVideoTransformers(),
		"config video transformer initialization failure")

	// Metadata and metafile manipulation.
	initOrExit(initMetaTransformers(),
		"config meta transformer initialization failure")

	// Special functions.
	initOrExit(initProgramFunctions(),
		"config program function initialization failure")
}

// execute more thoroughly handles settings created in the Viper init.
func execute() (err error) {
	// Batch pairs.
	if viper.IsSet(keys.BatchPairsInput) {
		if err := validation.ValidateAndSetBatchPairs(viper.GetStringSlice(keys.BatchPairsInput)); err != nil {
			return err
		}
	}

	// Concurrency.
	validation.ValidateAndSetConcurrencyLimit(viper.GetInt(keys.Concurrency))

	// Resource usage limits (CPU and memory).
	validation.ValidateAndSetMinFreeMem(viper.GetString(keys.MinFreeMemInput))
	validation.ValidateAndSetMaxCPU(viper.GetFloat64(keys.MaxCPU))

	// File extension settings.
	if err := validation.ValidateAndSetInputFiletypes(
		viper.GetStringSlice(keys.InputVideoExts),
		viper.GetStringSlice(keys.InputMetaExts),
	); err != nil {
		return err
	}

	// File filter settings.
	if viper.IsSet(keys.FilePrefixes) {
		validation.ValidateAndSetFileFilters(keys.FilePrefixes, viper.GetStringSlice(keys.FilePrefixes))
	}
	if viper.IsSet(keys.FileSuffixes) {
		validation.ValidateAndSetFileFilters(keys.FileSuffixes, viper.GetStringSlice(keys.FileSuffixes))
	}
	if viper.IsSet(keys.FileContains) {
		validation.ValidateAndSetFileFilters(keys.FileContains, viper.GetStringSlice(keys.FileContains))
	}
	if viper.IsSet(keys.FileOmits) {
		validation.ValidateAndSetFileFilters(keys.FileOmits, viper.GetStringSlice(keys.FileOmits))
	}

	// Output directory.
	if viper.IsSet(keys.OutputDirectory) {
		if _, _, err := sharedvalidation.ValidateDirectory(viper.GetString(keys.OutputDirectory), true, sharedtemplates.MetarrTemplateTags); err != nil {
			return err
		}
	}

	// Filetype to output as.
	if viper.IsSet(keys.OutputFiletype) {
		if err := validation.ValidateAndSetOutputFiletype(viper.GetString(keys.OutputFiletype)); err != nil {
			return err
		}
	}

	// Meta overwrite and preserve flags.
	validation.ValidateAndSetMetaOverwritePreserve(
		viper.GetBool(keys.MOverwrite),
		viper.GetBool(keys.MPreserve),
	)

	// Verify user metafile purge settings.
	if viper.IsSet(keys.MetaPurge) {
		if err := validation.ValidateAndSetPurgeMetafiles(viper.GetString(keys.MetaPurge)); err != nil {
			return err
		}
	}

	// Verify the audio codec entries.
	if viper.IsSet(keys.TranscodeAudioCodecInput) {
		if _, _, err := sharedparsing.ParseAudioCodecMappings(viper.GetStringSlice(keys.TranscodeAudioCodecInput)); err != nil {
			return fmt.Errorf("invalid --%s: %w", keys.TranscodeAudioCodecInput, err)
		}
	}

	// Parse GPU settings and set commands.
	// Retrieve Viper strings.
	var accel string
	if viper.IsSet(keys.TranscodeGPU) {
		accel = viper.GetString(keys.TranscodeGPU)
	}

	nodePath := ""
	if viper.IsSet(keys.TranscodeGPUNode) {
		nodePath = viper.GetString(keys.TranscodeGPUNode)
	}

	// Validate GPU.
	if accel != "" {
		if a, err := validation.ValidateGPUAcceleration(accel, nodePath); err != nil {
			return err
		} else if a != accel {
			viper.Set(keys.TranscodeGPU, a)
		}
	}

	if t := viper.GetString(keys.Thumbnail); t != "" {
		if err := validation.ValidateThumbnail(t, viper.GetBool(keys.StripThumbnails)); err != nil {
			return err
		}
		// FFmpeg reads a relative name like "cover:1.jpg" as a protocol.
		if !parsing.IsHTTPURL(t) {
			abs, err := filepath.Abs(t)
			if err != nil {
				return fmt.Errorf("failed to make --%s path %q absolute: %w", keys.Thumbnail, t, err)
			}
			viper.Set(keys.Thumbnail, abs)
		}
	}

	if viper.IsSet(keys.TranscodeVideoCodecInput) {
		if _, _, err := sharedparsing.ParseCodecMappings(viper.GetStringSlice(keys.TranscodeVideoCodecInput), sharedvalidation.ValidateVideoCodec); err != nil {
			return fmt.Errorf("invalid --%s: %w", keys.TranscodeVideoCodecInput, err)
		}
	}
	if viper.IsSet(keys.TranscodeVideoArgs) {
		if err := validation.ValidateAndSetVideoArgs(viper.GetStringSlice(keys.TranscodeVideoArgs)); err != nil {
			return err
		}
	}
	if viper.IsSet(keys.TranscodeAudioArgs) {
		if _, err := sharedparsing.ParseAudioEncoderArgs(viper.GetStringSlice(keys.TranscodeAudioArgs)); err != nil {
			return fmt.Errorf("invalid --%s: %w", keys.TranscodeAudioArgs, err)
		}
	}
	if viper.IsSet(keys.VideoCompressionThresholds) {
		if _, err := sharedparsing.ParseVideoCompressionThresholds(viper.GetStringSlice(keys.VideoCompressionThresholds)); err != nil {
			return fmt.Errorf("invalid --%s: %w", keys.VideoCompressionThresholds, err)
		}
	}
	if viper.IsSet(keys.AudioCompressionThresholds) {
		if _, err := sharedparsing.ParseAudioCompressionThresholds(viper.GetStringSlice(keys.AudioCompressionThresholds)); err != nil {
			return fmt.Errorf("invalid --%s: %w", keys.AudioCompressionThresholds, err)
		}
	}
	if viper.IsSet(keys.TranscodeMinSaving) {
		if _, err := sharedvalidation.ValidateTranscodeMinSaving(viper.GetString(keys.TranscodeMinSaving)); err != nil {
			return fmt.Errorf("invalid --%s: %w", keys.TranscodeMinSaving, err)
		}
	}
	if viper.IsSet(keys.TranscodeMinVMAF) {
		if _, err := sharedvalidation.ValidateTranscodeMinVMAF(viper.GetString(keys.TranscodeMinVMAF)); err != nil {
			return fmt.Errorf("invalid --%s: %w", keys.TranscodeMinVMAF, err)
		}
	}
	if viper.IsSet(keys.TranscodeMinAvgVMAF) {
		if _, err := sharedvalidation.ValidateTranscodeMinVMAF(viper.GetString(keys.TranscodeMinAvgVMAF)); err != nil {
			return fmt.Errorf("invalid --%s: %w", keys.TranscodeMinAvgVMAF, err)
		}
	}
	if viper.IsSet(keys.ExtraFFmpegArgs) {
		if err := validation.ValidateExtraFFmpegArgs(viper.GetString(keys.ExtraFFmpegArgs)); err != nil {
			return err
		}
	}

	// Codecs the output container can't hold are refused before any file is touched.
	if ext := viper.GetString(keys.OutputFiletype); ext != "" {
		if err := sharedvalidation.ValidateCodecsForContainer(ext,
			viper.GetStringSlice(keys.TranscodeVideoCodecInput), viper.GetStringSlice(keys.TranscodeAudioCodecInput)); err != nil {
			return err
		}
	}

	// Encoder settings that can't work are refused before any file is touched.
	if err := validation.ValidateEncoderSettings(); err != nil {
		return err
	}

	// Get meta operations and other transformations.
	if err := initTransformations(); err != nil {
		return err
	}
	return nil
}

// initTransformations initializes text replacement flags.
func initTransformations() error {
	// Set rename flag.
	validation.ValidateAndSetRenameFlag(viper.GetString(keys.RenameStyle))

	// Validate filename operations.
	if viper.IsSet(keys.FilenameOpsInput) {
		if err := validation.ValidateAndSetFilenameOps(viper.GetStringSlice(keys.FilenameOpsInput)); err != nil {
			return err
		}
	}

	// Validate meta operations.
	if viper.IsSet(keys.MetaOpsInput) {
		if err := validation.ValidateAndSetMetaOps(viper.GetStringSlice(keys.MetaOpsInput)); err != nil {
			return err
		}
	}

	// Validate filter-gated meta operations.
	if viper.IsSet(keys.FilteredMetaOpsInput) {
		if err := validation.ValidateAndSetFilteredMetaOps(viper.GetStringSlice(keys.FilteredMetaOpsInput)); err != nil {
			return err
		}
	}

	// Validate filter-gated filename operations.
	if viper.IsSet(keys.FilteredFilenameOpsInput) {
		if err := validation.ValidateAndSetFilteredFilenameOps(viper.GetStringSlice(keys.FilteredFilenameOpsInput)); err != nil {
			return err
		}
	}
	return nil
}
