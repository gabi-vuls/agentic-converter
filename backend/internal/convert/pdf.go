package convert

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/davidbyttow/govips/v2/vips"
	"github.com/go-pdf/fpdf"
)

// pdfPageLongSide is the length (in PDF points) of the longest side of each
// page when building a PDF from images. The full-resolution image is embedded
// regardless; this only sets the page rectangle, which viewers scale to fit.
const pdfPageLongSide = 720.0 // 10 inches at 72pt/in

// ImagesToPDF combines the given images into a single multi-page PDF — one
// image per page, in the order provided, with each page sized to its image
// (no margins). Resize/strip options apply; quality controls JPEG page encoding.
func ImagesToPDF(inputs []string, dstPath string, opt Options) error {
	if len(inputs) == 0 {
		return fmt.Errorf("no images to combine")
	}

	pdf := fpdf.NewCustom(&fpdf.InitType{
		UnitStr: "pt",
		Size:    fpdf.SizeType{Wd: pdfPageLongSide, Ht: pdfPageLongSide},
	})
	pdf.SetAutoPageBreak(false, 0)

	for i, in := range inputs {
		buf, imgType, w, h, err := renderForPDF(in, opt)
		if err != nil {
			return fmt.Errorf("page %d (%s): %w", i+1, filepath.Base(in), err)
		}

		// Page rectangle keeps the image's aspect ratio; longest side fixed.
		pw, ph := pageSize(w, h)
		pdf.AddPageFormat("P", fpdf.SizeType{Wd: pw, Ht: ph})

		name := fmt.Sprintf("p%d", i)
		opts := fpdf.ImageOptions{ImageType: imgType}
		pdf.RegisterImageOptionsReader(name, opts, bytes.NewReader(buf))
		pdf.ImageOptions(name, 0, 0, pw, ph, false, opts, 0, "")

		if pdf.Err() {
			return fmt.Errorf("assemble page %d: %v", i+1, pdf.Error())
		}
	}

	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer out.Close()
	return pdf.Output(out)
}

// renderForPDF loads an image, applies resize/strip, and encodes it to bytes
// suitable for embedding in a PDF (PNG when it has transparency, else JPEG).
func renderForPDF(srcPath string, opt Options) (buf []byte, imgType string, w, h int, err error) {
	img, err := vips.NewImageFromFile(srcPath)
	if err != nil {
		return nil, "", 0, 0, err
	}
	defer img.Close()

	_ = img.AutoRotate()
	if err := applyResize(img, opt.MaxDimension); err != nil {
		return nil, "", 0, 0, err
	}
	if opt.StripMetadata {
		_ = img.RemoveMetadata()
	}

	if img.HasAlpha() {
		b, _, err := img.ExportPng(&vips.PngExportParams{Compression: 6, StripMetadata: opt.StripMetadata})
		if err != nil {
			return nil, "", 0, 0, err
		}
		return b, "PNG", img.Width(), img.Height(), nil
	}
	b, _, err := img.ExportJpeg(&vips.JpegExportParams{Quality: quality(opt.Quality, 82), StripMetadata: opt.StripMetadata})
	if err != nil {
		return nil, "", 0, 0, err
	}
	return b, "JPG", img.Width(), img.Height(), nil
}

// PageOut describes one image produced from a PDF page.
type PageOut struct {
	Path string
	Name string
	Size int64
}

// PDFToImages renders each page of a PDF to an image in the target format,
// writing files into dstDir named "<base>-<page>.<ext>".
func PDFToImages(pdfPath, dstDir, base string, opt Options, dpi int) ([]PageOut, error) {
	format, ok := LookupOutput(opt.TargetFormat)
	if !ok {
		return nil, fmt.Errorf("unsupported target format %q", opt.TargetFormat)
	}
	if dpi <= 0 {
		dpi = 150
	}

	// Probe page count from the first page. govips reads the file itself, so
	// libvips "[option]" filename syntax doesn't apply — pass an ImportParams.
	probeParams := vips.NewImportParams()
	probeParams.Density.Set(72)
	probe, err := vips.LoadImageFromFile(pdfPath, probeParams)
	if err != nil {
		return nil, fmt.Errorf("open pdf: %w", err)
	}
	pages := probe.Pages()
	probe.Close()
	if pages < 1 {
		pages = 1
	}

	width := len(fmt.Sprintf("%d", pages))
	var outs []PageOut
	for i := 0; i < pages; i++ {
		params := vips.NewImportParams()
		params.Page.Set(i)
		params.NumPages.Set(1)
		params.Density.Set(dpi)
		img, err := vips.LoadImageFromFile(pdfPath, params)
		if err != nil {
			return nil, fmt.Errorf("render page %d: %w", i+1, err)
		}
		_ = img.AutoRotate()
		if err := applyResize(img, opt.MaxDimension); err != nil {
			img.Close()
			return nil, err
		}
		// PDF pages render with an alpha channel; flatten onto white for formats
		// that don't support transparency so pages don't go black.
		if img.HasAlpha() && (opt.TargetFormat == "jpeg" || opt.TargetFormat == "gif" || opt.TargetFormat == "tiff") {
			_ = img.Flatten(&vips.Color{R: 255, G: 255, B: 255})
		}
		if opt.StripMetadata {
			_ = img.RemoveMetadata()
		}

		buf, err := encode(img, opt)
		img.Close()
		if err != nil {
			return nil, fmt.Errorf("encode page %d: %w", i+1, err)
		}

		name := fmt.Sprintf("%s-%0*d%s", base, width, i+1, format.Ext)
		path := filepath.Join(dstDir, fmt.Sprintf("page-%0*d%s", width, i+1, format.Ext))
		if err := os.WriteFile(path, buf, 0o644); err != nil {
			return nil, err
		}
		outs = append(outs, PageOut{Path: path, Name: name, Size: int64(len(buf))})
	}
	return outs, nil
}

// applyResize shrinks the image so its longest edge is at most maxDimension,
// never upscaling. A maxDimension <= 0 is a no-op.
func applyResize(img *vips.ImageRef, maxDimension int) error {
	if maxDimension <= 0 {
		return nil
	}
	longest := img.Width()
	if img.Height() > longest {
		longest = img.Height()
	}
	if longest <= maxDimension {
		return nil
	}
	return img.ThumbnailWithSize(maxDimension, maxDimension, vips.InterestingNone, vips.SizeDown)
}

// pageSize returns a page rectangle with the image's aspect ratio whose longest
// side equals pdfPageLongSide.
func pageSize(w, h int) (float64, float64) {
	if w <= 0 || h <= 0 {
		return pdfPageLongSide, pdfPageLongSide
	}
	if w >= h {
		return pdfPageLongSide, pdfPageLongSide * float64(h) / float64(w)
	}
	return pdfPageLongSide * float64(w) / float64(h), pdfPageLongSide
}
