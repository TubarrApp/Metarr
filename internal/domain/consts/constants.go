// Package consts holds global unchanging constants and variables.
package consts

import "time"

// CopyCheckSeconds is how much of a stream a trial copy takes.
const CopyCheckSeconds = "5"

// Samples encoded to check that a codec entry ending in "?" saves enough space.
const (
	SampleLength     = 20 * time.Second // Length of each sample.
	SampleEvery      = 12 * time.Minute // One sample per this much of the stream.
	MaxSamples       = 10
	WholeStreamShare = 0.85 // Samples covering this share of a stream or more give way to the whole stream.
	VMAFModel        = "vmaf_v0.6.1"
	VMAFModel4K      = "vmaf_4k_v0.6.1" // For videos larger than 2560x1440.
	VMAFFrameRate    = "25"             // Both samples are read at this rate, so frame N is compared with frame N.
)

// Browser name constants.
const (
	BrowserChrome  = "chrome"
	BrowserEdge    = "edge"
	BrowserFirefox = "firefox"
	BrowserSafari  = "safari"
)

// Bytes.
const (
	KB = 1024
	MB = 1024 * 1024
	GB = 1024 * 1024 * 1024
)

// Program.
const (
	TimeSfx = "T00:00:00Z"
)

// Webpage tags.
var (
	// Ensure lengths match.
	WebDateTags        = [...]string{"release-date", "upload-date", "date", "date-text", "text-date"}
	WebDescriptionTags = [...]string{"description", "longdescription", "long-description", "summary", "synopsis",
		"check-for-urls"}

	// Credits tags, and nested elements.
	WebCreditsTags      = [...]string{"creator", "uploader", "uploaded-by", "uploaded_by", "channel-name", "claim-preview__title"}
	WebCreditsSelectors = map[string]string{
		"claim-preview__title":               "truncated-text",
		`script[type="application/ld+json"]`: "author.name",
	}

	WebTitleTags = [...]string{"video-title", "video-name"}
)
