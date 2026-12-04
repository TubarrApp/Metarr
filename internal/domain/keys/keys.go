// Package keys holds keys relating to terminal commands, and internal Viper/Cobra keys.
package keys

import "github.com/TubarrApp/gocommon/sharedconsts"

// Terminal keys. Those from sharedconsts are the flags Tubarr passes.
const (
	BatchPairsInput string = "batch-pairs"
	VideoDirs       string = "video-directory"
	VideoFiles      string = sharedconsts.MetarrFlagVideoFile
	MetaDirs        string = "meta-directory"
	MetaFiles       string = sharedconsts.MetarrFlagMetaFile
	MetaPurge       string = "purge-metafile"

	ConfigPath string = "config-file"

	InputMetaExts  string = "input-meta-exts"
	InputVideoExts string = "input-video-exts"
	FilePrefixes   string = "filter-prefix"
	FileSuffixes   string = "filter-suffix"
	FileContains   string = "filter-contains"
	FileOmits      string = "filter-omits"

	Concurrency     string = "concurrency"
	MaxCPU          string = sharedconsts.MetarrFlagMaxCPU
	MinFreeMemInput string = sharedconsts.MetarrFlagMinFreeMem

	FilenameOpsInput         string = sharedconsts.MetarrFlagFilenameOps
	FilteredFilenameOpsInput string = "filtered-filename-ops"
	RenameStyle              string = sharedconsts.MetarrFlagRenameStyle

	MetaOpsInput         string = sharedconsts.MetarrFlagMetaOps
	FilteredMetaOpsInput string = "filtered-meta-ops"
	WriteNFO             string = sharedconsts.MetarrFlagWriteNFO

	DebugLevel         string = sharedconsts.MetarrFlagDebug
	SkipVideos         string = "skip-videos"
	NoFileOverwrite    string = "no-file-overwrite"
	PurgeOriginalVideo string = sharedconsts.MetarrFlagPurgeOriginalVideo

	Benchmarking    string = "benchmark"
	OutputFiletype  string = sharedconsts.MetarrFlagOutputExt
	OutputDirectory string = sharedconsts.MetarrFlagOutputDirectory

	TranscodeGPU               string = sharedconsts.MetarrFlagTranscodeGPU
	TranscodeGPUNode           string = sharedconsts.MetarrFlagTranscodeGPUNode
	TranscodeAudioCodecInput   string = sharedconsts.MetarrFlagTranscodeAudioCodecs
	TranscodeVideoCodecInput   string = sharedconsts.MetarrFlagTranscodeVideoCodecs
	TranscodeVideoArgs         string = sharedconsts.MetarrFlagTranscodeVideoArgs
	TranscodeAudioArgs         string = sharedconsts.MetarrFlagTranscodeAudioArgs
	VideoCompressionThresholds string = sharedconsts.MetarrFlagVideoCompressionThresholds
	AudioCompressionThresholds string = sharedconsts.MetarrFlagAudioCompressionThresholds
	TranscodeMinSaving         string = sharedconsts.MetarrFlagTranscodeMinSaving
	TranscodeMinVMAF           string = sharedconsts.MetarrFlagTranscodeMinVMAF
	TranscodeMinAvgVMAF        string = sharedconsts.MetarrFlagTranscodeMinAvgVMAF

	ExtraFFmpegArgs      string = sharedconsts.MetarrFlagExtraFFmpegArgs
	ForceWriteThumbnails string = "force-write-thumbnail"
	Thumbnail            string = sharedconsts.MetarrFlagThumbnail
	StripThumbnails      string = sharedconsts.MetarrFlagStripThumbnail
)

// Primary program.
const (
	MinFreeMem string = "minFreeMem"
)

// Files and directories.
const (
	MetaPurgeEnum string = "metaPurgeEnum"
)

// Filter for files.
const (
	InputVExts string = "inputVideoExtsEnum"
	InputMExts string = "inputMetaExtsEnum"
)

// Filename edits.
const (
	Rename string = "Rename"
)

// Meta edits.
const (
	MOverwrite string = sharedconsts.MetarrFlagMetaOverwrite
	MPreserve  string = "meta-preserve"
)

// Internal filename operation keys. Not exposed to end user.
const (
	BatchPairs                string = "INTERNAL-batch-files"
	FilenameOpsModels         string = "INTERNAL-filename-ops"
	MetaOpsModels             string = "INTERNAL-meta-ops"
	MetaOpsFlat               string = "INTERNAL-meta-ops-flat"
	FilteredMetaOpsModels     string = "INTERNAL-filtered-meta-ops"
	FilenameOpsFlat           string = "INTERNAL-filename-ops-flat"
	FilteredFilenameOpsModels string = "INTERNAL-filtered-filename-ops"
	TranscodeVideoArgsMap     string = "INTERNAL-transcode-video-args"
)
