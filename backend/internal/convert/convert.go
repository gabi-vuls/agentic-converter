// Package convert wraps libvips (govips) to probe and convert images.
package convert

import (
	"fmt"
	"os"

	"github.com/davidbyttow/govips/v2/vips"
)

// Startup initialises libvips. Call once at process start; pair with Shutdown.
func Startup() {
	// Keep libvips quiet except for real errors, and cap the operation cache so
	// memory stays low on modest hardware.
	vips.LoggingSettings(nil, vips.LogLevelError)
	vips.Startup(&vips.Config{
		MaxCacheMem:  64 * 1024 * 1024,
		MaxCacheSize: 100,
	})
}

// Shutdown releases libvips resources.
func Shutdown() { vips.Shutdown() }

// Probe holds the metadata we surface to the UI after upload.
type Probe struct {
	Format string `json:"format"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// ProbeFile loads an image just far enough to read its format and dimensions.
func ProbeFile(path string) (Probe, error) {
	img, err := vips.NewImageFromFile(path)
	if err != nil {
		return Probe{}, err
	}
	defer img.Close()
	return Probe{
		Format: SourceName(img.Format()),
		Width:  img.Width(),
		Height: img.Height(),
	}, nil
}

// Options controls a single conversion.
type Options struct {
	TargetFormat  string // output format key, e.g. "webp"
	Quality       int    // 1-100 for lossy formats; 0 uses a sensible default
	MaxDimension  int    // cap the longest edge in px; 0 disables resizing (never upscales)
	StripMetadata bool   // drop EXIF/ICC (incl. GPS) before encoding
}

// Convert reads srcPath, applies the options, and writes the encoded result to
// dstPath. It returns an error if the target format is unsupported or any
// libvips step fails.
func Convert(srcPath, dstPath string, opt Options) error {
	if _, ok := LookupOutput(opt.TargetFormat); !ok {
		return fmt.Errorf("unsupported target format %q", opt.TargetFormat)
	}

	img, err := vips.NewImageFromFile(srcPath)
	if err != nil {
		return fmt.Errorf("load image: %w", err)
	}
	defer img.Close()

	// Bake EXIF orientation into pixels so the result looks right even after we
	// strip metadata or re-encode to a format that ignores orientation tags.
	_ = img.AutoRotate()

	if err := applyResize(img, opt.MaxDimension); err != nil {
		return fmt.Errorf("resize: %w", err)
	}

	if opt.StripMetadata {
		// RemoveMetadata covers HEIC export, whose params have no strip flag.
		_ = img.RemoveMetadata()
	}

	buf, err := encode(img, opt)
	if err != nil {
		return fmt.Errorf("encode %s: %w", opt.TargetFormat, err)
	}
	if err := os.WriteFile(dstPath, buf, 0o644); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

func encode(img *vips.ImageRef, opt Options) ([]byte, error) {
	strip := opt.StripMetadata
	switch opt.TargetFormat {
	case "jpeg":
		buf, _, err := img.ExportJpeg(&vips.JpegExportParams{Quality: quality(opt.Quality, 82), StripMetadata: strip, OptimizeCoding: true})
		return buf, err
	case "png":
		buf, _, err := img.ExportPng(&vips.PngExportParams{Compression: 6, StripMetadata: strip})
		return buf, err
	case "webp":
		buf, _, err := img.ExportWebp(&vips.WebpExportParams{Quality: quality(opt.Quality, 80), StripMetadata: strip})
		return buf, err
	case "avif":
		buf, _, err := img.ExportAvif(&vips.AvifExportParams{Quality: quality(opt.Quality, 55), StripMetadata: strip})
		return buf, err
	case "heic":
		buf, _, err := img.ExportHeif(&vips.HeifExportParams{Quality: quality(opt.Quality, 80)})
		return buf, err
	case "tiff":
		buf, _, err := img.ExportTiff(&vips.TiffExportParams{Quality: quality(opt.Quality, 85), StripMetadata: strip})
		return buf, err
	case "gif":
		buf, _, err := img.ExportGIF(&vips.GifExportParams{StripMetadata: strip})
		return buf, err
	default:
		return nil, fmt.Errorf("unsupported target format %q", opt.TargetFormat)
	}
}

// quality clamps a user-supplied quality to 1-100, falling back to def when 0.
func quality(q, def int) int {
	if q <= 0 {
		return def
	}
	if q > 100 {
		return 100
	}
	return q
}
