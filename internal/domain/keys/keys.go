// Package keys holds keys relating to terminal commands, and internal Viper/Cobra keys.
package keys

// Terminal keys.
const (
	BatchPairsInput string = "batch-pairs"
	VideoDirs       string = "video-directory"
	VideoFiles      string = "video-file"
	MetaDirs        string = "meta-directory"
	MetaFiles       string = "meta-file"
	MetaPurge       string = "purge-metafile"

	ConfigPath string = "config-file"

	InputMetaExts  string = "input-meta-exts"
	InputVideoExts string = "input-video-exts"
	FilePrefixes   string = "filter-prefix"
	FileSuffixes   string = "filter-suffix"
	FileContains   string = "filter-contains"
	FileOmits      string = "filter-omits"

	Concurrency     string = "concurrency"
	MaxCPU          string = "max-cpu"
	MinFreeMemInput string = "min-free-mem"

	FilenameOpsInput         string = "filename-ops"
	FilteredFilenameOpsInput string = "filtered-filename-ops"
	RenameStyle              string = "rename-style"

	MetaOpsInput         string = "meta-ops"
	FilteredMetaOpsInput string = "filtered-meta-ops"
	WriteNFO             string = "write-nfo"

	DebugLevel         string = "debug"
	SkipVideos         string = "skip-videos"
	NoFileOverwrite    string = "no-file-overwrite"
	PurgeOriginalVideo string = "purge-original-video"

	Benchmarking    string = "benchmark"
	OutputFiletype  string = "output-ext"
	OutputDirectory string = "output-directory"

	TranscodeGPU               string = "transcode-gpu"
	TranscodeGPUNode           string = "transcode-gpu-node"
	TranscodeAudioCodecInput   string = "transcode-audio-codecs"
	TranscodeVideoCodecInput   string = "transcode-video-codecs"
	TranscodeVideoArgs         string = "transcode-video-args"
	TranscodeAudioArgs         string = "transcode-audio-args"
	VideoCompressionThresholds string = "video-compression-thresholds"
	AudioCompressionThresholds string = "audio-compression-thresholds"
	TranscodeMinSaving         string = "transcode-min-saving"
	TranscodeMinVMAF           string = "transcode-min-vmaf"
	TranscodeMinAvgVMAF        string = "transcode-min-avg-vmaf"

	ExtraFFmpegArgs      string = "extra-ffmpeg-args"
	ForceWriteThumbnails string = "force-write-thumbnail"
	Thumbnail            string = "thumbnail"
	StripThumbnails      string = "strip-thumbnail"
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
	MOverwrite string = "meta-overwrite"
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
