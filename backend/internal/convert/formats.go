package convert

import "github.com/davidbyttow/govips/v2/vips"

// Format describes a target output format the user can convert to.
type Format struct {
	Key   string `json:"key"`   // stable identifier used by the API/UI, e.g. "jpeg"
	Label string `json:"label"` // human label, e.g. "JPEG"
	Ext   string `json:"ext"`   // file extension including dot, e.g. ".jpg"
	MIME  string `json:"mime"`  // MIME type for download responses
	Lossy bool   `json:"lossy"` // whether a quality setting applies
}

// OutputFormats is the ordered list of formats we can encode to. It drives the
// frontend dropdowns via GET /api/formats and validation on convert.
var OutputFormats = []Format{
	{Key: "jpeg", Label: "JPEG", Ext: ".jpg", MIME: "image/jpeg", Lossy: true},
	{Key: "png", Label: "PNG", Ext: ".png", MIME: "image/png", Lossy: false},
	{Key: "webp", Label: "WebP", Ext: ".webp", MIME: "image/webp", Lossy: true},
	{Key: "avif", Label: "AVIF", Ext: ".avif", MIME: "image/avif", Lossy: true},
	{Key: "heic", Label: "HEIC", Ext: ".heic", MIME: "image/heic", Lossy: true},
	{Key: "tiff", Label: "TIFF", Ext: ".tiff", MIME: "image/tiff", Lossy: false},
	{Key: "gif", Label: "GIF", Ext: ".gif", MIME: "image/gif", Lossy: false},
}

var outputByKey = func() map[string]Format {
	m := make(map[string]Format, len(OutputFormats))
	for _, f := range OutputFormats {
		m[f.Key] = f
	}
	return m
}()

// LookupOutput returns the output format for a key and whether it is supported.
func LookupOutput(key string) (Format, bool) {
	f, ok := outputByKey[key]
	return f, ok
}

// CompressTarget is the special target key meaning "keep the source format and
// just re-encode" — i.e. compress-only mode.
const CompressTarget = "original"

// ResolveCompress maps a detected source format to the output format key we'd
// use to re-encode it in place. Returns false for sources we can't write back
// (e.g. bmp, pdf, svg).
func ResolveCompress(sourceFormat string) (string, bool) {
	switch sourceFormat {
	case "jpeg", "png", "webp", "avif", "heic", "tiff", "gif":
		_, ok := outputByKey[sourceFormat]
		return sourceFormat, ok
	default:
		return "", false
	}
}

// sourceNames maps the libvips-detected image type to a friendly format key,
// used purely to display "from" format in the UI after upload.
var sourceNames = map[vips.ImageType]string{
	vips.ImageTypeJPEG: "jpeg",
	vips.ImageTypePNG:  "png",
	vips.ImageTypeWEBP: "webp",
	vips.ImageTypeHEIF: "heic",
	vips.ImageTypeAVIF: "avif",
	vips.ImageTypeTIFF: "tiff",
	vips.ImageTypeGIF:  "gif",
	vips.ImageTypeBMP:  "bmp",
	vips.ImageTypePDF:  "pdf",
	vips.ImageTypeSVG:  "svg",
}

// SourceName returns a friendly name for a detected libvips image type.
func SourceName(t vips.ImageType) string {
	if name, ok := sourceNames[t]; ok {
		return name
	}
	return "unknown"
}
