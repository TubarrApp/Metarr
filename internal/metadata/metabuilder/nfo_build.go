package metabuilder

import (
	"fmt"
	"metarr/internal/domain/keys"
	"metarr/internal/domain/logger"
	"metarr/internal/models"
	"path/filepath"
	"strings"

	"github.com/TubarrApp/gocommon/abstractions"
	"github.com/TubarrApp/gocommon/sharedconsts"
	"github.com/TubarrApp/gocommon/sharedvalidation"
)

// NFO constants.
const (
	xmlDeclaration = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
)

// BuildNFOContents builds the NFO contents from the provided FileData.
func BuildNFOContents(fd *models.FileData) (result string, err error) {
	if fd == nil {
		return "", fmt.Errorf("FileData is nil for input, cannot build NFO contents")
	}
	if strings.ToLower(filepath.Ext(fd.MetaFilePath)) == sharedconsts.MExtNFO {
		logger.Pl.D(1, "Meta file path %q already NFO, skipping NFO conversion...", fd.MetaFilePath)
		return "", nil
	}

	tags := ""
	// Add title.
	if fd.MTitleDesc != nil {
		tags += addTitlesAndDescriptionsToNFO(fd.MTitleDesc)
	}

	// Add year.
	if fd.MDates != nil {
		tags += addDatesToNFO(fd.MDates)
	}

	// Add show data.
	if fd.MShowData != nil {
		tags += addShowDataToNFO(fd.MShowData)
	}

	// Add credits to NFO.
	if fd.MCredits != nil {
		tags += addCreditsToNFO(fd.MCredits)
	}

	// Add other data to NFO.
	if fd.MOther != nil {
		tags += addOtherDataToNFO(fd.MOther)
	}

	// Add web data to NFO.
	if fd.MWebData != nil {
		tags += addWebDataToNFO(fd.MWebData)
	}

	if tags == "" {
		logger.Pl.D(1, "No metadata fields populated for %q, no NFO contents to write", fd.MetaFilePath)
		return "", nil
	}

	root := nfoRootFor(fd.MShowData)
	return fmt.Sprintf("%s\n<%s>\n%s</%s>", xmlDeclaration, root, tags, root), nil
}

// nfoRootFor picks the NFO root element based on whether the file looks like a TV episode.
func nfoRootFor(s *models.MetadataShowData) string {
	if s == nil {
		return models.NFORootMovie
	}
	if s.EpisodeID != "" || s.EpisodeSort != "" || s.SeasonNumber != "" {
		return models.NFORootEpisode
	}
	return models.NFORootMovie
}

// addOtherDataToNFO adds other data information to the NFO string based on the provided MetadataOtherData.
func addOtherDataToNFO(od *models.MetadataOtherData) (o string) {
	if od == nil {
		logger.Pl.W("MetadataOther is nil, skipping other data addition to NFO.")
		return ""
	}

	// One element per genre and tag, as media servers don't split on commas.
	for _, g := range makeUniqueArray(strings.Split(od.Genre, ",")) {
		o += indentNFO(fmt.Sprintf("<genre>%s</genre>\n", escapeNFO(g)), 1)
	}
	for _, tag := range makeUniqueArray(strings.Split(od.Keywords, ",")) {
		o += indentNFO(fmt.Sprintf("<tag>%s</tag>\n", escapeNFO(tag)), 1)
	}
	if od.HDVideo != "" {
		o += indentNFO(fmt.Sprintf("<hdvideo>%s</hdvideo>\n", escapeNFO(od.HDVideo)), 1)
	}
	// Kodi only reads originallanguage.
	if od.Language != "" {
		o += indentNFO(fmt.Sprintf("<language>%s</language>\n", escapeNFO(od.Language)), 1)
		o += indentNFO(fmt.Sprintf("<originallanguage>%s</originallanguage>\n", escapeNFO(od.Language)), 1)
	}
	if od.Runtime != "" {
		o += indentNFO(fmt.Sprintf("<runtime>%s</runtime>\n", escapeNFO(od.Runtime)), 1)
	}
	if od.VideoID != "" && od.Site != "" {
		o += indentNFO(fmt.Sprintf("<uniqueid type=\"%s\" default=\"true\">%s</uniqueid>\n", escapeNFO(od.Site), escapeNFO(od.VideoID)), 1)
	}

	return o
}

// addWebDataToNFO adds web data information to the NFO string based on the provided MetadataWebData.
func addWebDataToNFO(w *models.MetadataWebData) (o string) {
	if w == nil {
		logger.Pl.W("MetadataWebData is nil, skipping web data addition to NFO.")
		return ""
	}

	if w.WebpageURL != "" {
		o += indentNFO(fmt.Sprintf("<url>%s</url>\n", escapeNFO(w.WebpageURL)), 1)
	}

	// Leave thumbnails out when stripped, and out for a custom file (saved as a sidecar), or use a custom URL.
	thumb := w.Thumbnail
	if custom := abstractions.GetString(keys.Thumbnail); custom != "" {
		if !sharedvalidation.IsHTTPURL(custom) {
			logger.Pl.I("Leaving thumbnail %q out of the NFO, as a custom thumbnail file was set.", w.Thumbnail)
			return o
		}
		thumb = custom
	}
	if thumb == "" || abstractions.GetBool(keys.StripThumbnails) {
		return o
	}

	o += indentNFO(fmt.Sprintf("<thumb aspect=\"poster\">%s</thumb>\n", escapeNFO(thumb)), 1)
	o += indentNFO(fmt.Sprintf("<thumb>%s</thumb>\n", escapeNFO(thumb)), 1)
	o += indentNFO("<fanart>\n", 1)
	o += indentNFO(fmt.Sprintf("<thumb>%s</thumb>\n", escapeNFO(thumb)), 2)
	o += indentNFO("</fanart>\n", 1)

	return o
}

// addTitlesAndDescriptionsToNFO adds title and description information to the NFO string based on the provided MetadataTitleDesc.
func addTitlesAndDescriptionsToNFO(t *models.MetadataTitlesDescs) (o string) {
	if t == nil {
		logger.Pl.W("MetadataTitlesDescs is nil, skipping titles and descriptions addition to NFO.")
		return ""
	}

	// Add title.
	title := firstNonEmpty(t.Fulltitle, t.Title)
	if title != "" {
		o += indentNFO(fmt.Sprintf("<title>%s</title>\n", escapeNFO(title)), 1)
	}

	// Add plot.
	if description := firstNonEmpty(t.Description, t.LongDescription); description != "" {
		o += indentNFO(fmt.Sprintf("<plot>%s</plot>\n", escapeNFO(description)), 1)
	}

	// Add outline, kept whole as Kodi's default skin shows it in place of the plot.
	if outline := firstNonEmpty(t.Synopsis, t.Summary); outline != "" {
		o += indentNFO(fmt.Sprintf("<outline>%s</outline>\n", escapeNFO(outline)), 1)
	}

	// Add tagline. Setting all-titles also sets the subtitle, which adds nothing when it's the title.
	if t.Subtitle != "" && t.Subtitle != title {
		o += indentNFO(fmt.Sprintf("<tagline>%s</tagline>\n", escapeNFO(t.Subtitle)), 1)
	}

	return o
}

// addDatesToNFO adds date information to the NFO string based on the provided MetadataDates.
func addDatesToNFO(d *models.MetadataDates) (o string) {
	if d == nil {
		logger.Pl.W("MetadataDates is nil, skipping dates addition to NFO.")
		return ""
	}

	// Year.
	if d.Year != "" {
		o += indentNFO(fmt.Sprintf("<year>%s</year>\n", escapeNFO(d.Year)), 1)
	}

	// Premiered and aired, without any time of day.
	premiered, _, _ := strings.Cut(firstNonEmpty(d.OriginallyAvailableAt, d.CreationTime, d.ReleaseDate), "T")
	if premiered != "" {
		o += indentNFO(fmt.Sprintf("<premiered>%s</premiered>\n", escapeNFO(premiered)), 1)
		o += indentNFO(fmt.Sprintf("<aired>%s</aired>\n", escapeNFO(premiered)), 1)
	}

	// Released, without any time of day.
	released, _, _ := strings.Cut(firstNonEmpty(d.ReleaseDate, d.OriginallyAvailableAt, d.CreationTime), "T")
	if released != "" {
		o += indentNFO(fmt.Sprintf("<released>%s</released>\n", escapeNFO(released)), 1)
	}

	return o
}

// addCreditsToNFO adds credits information to the NFO string based on the provided MetadataCredits.
func addCreditsToNFO(c *models.MetadataCredits) (o string) {
	if c == nil {
		logger.Pl.W("MetadataCredits is nil, skipping credits addition to NFO.")
		return ""
	}

	// Add directors.
	for _, d := range makeUniqueArray(c.Directors, c.Director) {
		o += indentNFO(fmt.Sprintf("<director>%s</director>\n", escapeNFO(d)), 1)
	}

	// Add producers.
	for _, p := range makeUniqueArray(c.Producers, c.Producer) {
		o += indentNFO(fmt.Sprintf("<producer>%s</producer>\n", escapeNFO(p)), 1)
	}

	// Add actors.
	for _, a := range makeUniqueArray(c.Actors, c.Actor) {
		o += indentNFO("<actor>\n", 1)
		o += indentNFO(fmt.Sprintf("<name>%s</name>\n", escapeNFO(a)), 2)
		o += indentNFO("</actor>\n", 1)
	}

	// Add writers. Kodi only reads credits.
	for _, w := range makeUniqueArray(c.Writers, c.Writer) {
		o += indentNFO(fmt.Sprintf("<writer>%s</writer>\n", escapeNFO(w)), 1)
		o += indentNFO(fmt.Sprintf("<credits>%s</credits>\n", escapeNFO(w)), 1)
	}

	// Add studios.
	for _, s := range makeUniqueArray(c.Studios, c.Studio) {
		o += indentNFO(fmt.Sprintf("<studio>%s</studio>\n", escapeNFO(s)), 1)
	}

	// Add publishers.
	for _, pub := range makeUniqueArray(c.Publishers, c.Publisher) {
		o += indentNFO(fmt.Sprintf("<publisher>%s</publisher>\n", escapeNFO(pub)), 1)
	}

	return o
}

// addShowDataToNFO adds show data information to the NFO string based on the provided MetadataShowData.
func addShowDataToNFO(s *models.MetadataShowData) (o string) {
	if s == nil {
		logger.Pl.W("MetadataShowData is nil, skipping show data addition to NFO.")
		return ""
	}

	// Under an episodedetails root the show name belongs in showtitle. Else use set for movies.
	if s.Show != "" {
		if nfoRootFor(s) == models.NFORootEpisode {
			o += indentNFO(fmt.Sprintf("<showtitle>%s</showtitle>\n", escapeNFO(s.Show)), 1)
		} else {
			o += indentNFO(fmt.Sprintf("<set>%s</set>\n", escapeNFO(s.Show)), 1)
		}
	}
	// Media servers need the episode number, which yt-dlp gives as the sort value.
	if episode := firstNonEmpty(s.EpisodeSort, s.EpisodeID); episode != "" {
		o += indentNFO(fmt.Sprintf("<episode>%s</episode>\n", escapeNFO(episode)), 1)
	}
	if s.SeasonTitle != "" {
		o += indentNFO(fmt.Sprintf("<seasontitle>%s</seasontitle>\n", escapeNFO(s.SeasonTitle)), 1)
	}
	if s.SeasonNumber != "" {
		o += indentNFO(fmt.Sprintf("<season>%s</season>\n", escapeNFO(s.SeasonNumber)), 1)
	}

	return o
}

// firstNonEmpty returns the first non-empty string in the provided values.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
