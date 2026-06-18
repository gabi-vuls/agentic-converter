package server

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/gabi-vuls/agentic-converter/backend/internal/convert"
	"github.com/gabi-vuls/agentic-converter/backend/internal/store"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// GET /api/formats — drives the UI's target-format dropdowns.
func (s *Server) handleFormats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"outputFormats": convert.OutputFormats,
		"limits": map[string]any{
			"maxFiles":      s.cfg.MaxFiles,
			"maxFileSize":   s.cfg.MaxFileSize,
			"maxFileSizeMB": s.cfg.MaxFileSize / (1024 * 1024),
		},
	})
}

// POST /api/upload — multipart form with one or more "files" parts. Streams
// each part to disk, enforces count and per-file size limits, probes the image,
// and returns the created job with its file list.
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	mr, err := r.MultipartReader()
	if err != nil {
		writeErr(w, http.StatusBadRequest, "expected multipart form upload")
		return
	}

	job, err := s.store.CreateJob()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not create job")
		return
	}

	// Initialise as an empty slice so it serialises as [] rather than null.
	rejected := make([]map[string]string, 0)
	count := 0

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.store.Delete(job.ID)
			writeErr(w, http.StatusBadRequest, "malformed upload")
			return
		}
		if part.FormName() != "files" || part.FileName() == "" {
			continue
		}
		original := sanitizeName(part.FileName())

		if count >= s.cfg.MaxFiles {
			rejected = append(rejected, map[string]string{"name": original, "reason": fmt.Sprintf("exceeds %d-file limit", s.cfg.MaxFiles)})
			continue
		}

		inPath := filepath.Join(job.Dir, "in", uuid.NewString())
		size, err := streamToFile(part, inPath, s.cfg.MaxFileSize)
		if err != nil {
			_ = os.Remove(inPath)
			reason := "could not save file"
			if errors.Is(err, errTooLarge) {
				reason = fmt.Sprintf("exceeds %d MB limit", s.cfg.MaxFileSize/(1024*1024))
			}
			rejected = append(rejected, map[string]string{"name": original, "reason": reason})
			continue
		}

		probe, err := convert.ProbeFile(inPath)
		if err != nil {
			_ = os.Remove(inPath)
			rejected = append(rejected, map[string]string{"name": original, "reason": "not a recognised image"})
			continue
		}

		job.AddFile(original, probe.Format, probe.Width, probe.Height, size, inPath)
		count++
	}

	if count == 0 {
		s.store.Delete(job.ID)
		writeErr(w, http.StatusBadRequest, "no valid images were uploaded")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"jobId":    job.ID,
		"files":    job.Files(),
		"rejected": rejected,
	})
}

type convertItem struct {
	FileID        string `json:"fileId"`
	TargetFormat  string `json:"targetFormat"`
	Quality       int    `json:"quality"`
	MaxDimension  int    `json:"maxDimension"`
	StripMetadata bool   `json:"stripMetadata"`
}

type convertRequest struct {
	Items []convertItem `json:"items"`
}

// POST /api/jobs/{jobID}/convert — converts each requested file using a bounded
// worker pool, then returns the updated file list.
func (s *Server) handleConvert(w http.ResponseWriter, r *http.Request) {
	job, ok := s.store.Get(chi.URLParam(r, "jobID"))
	if !ok {
		writeErr(w, http.StatusNotFound, "job not found or expired")
		return
	}

	var req convertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Items) == 0 {
		writeErr(w, http.StatusBadRequest, "expected a non-empty items list")
		return
	}

	// Validate every requested format up front. CompressTarget ("original")
	// is resolved per-file later, so it's allowed here.
	for _, it := range req.Items {
		if it.TargetFormat == convert.CompressTarget {
			continue
		}
		if _, ok := convert.LookupOutput(it.TargetFormat); !ok {
			writeErr(w, http.StatusBadRequest, "unsupported target format: "+it.TargetFormat)
			return
		}
	}

	sem := make(chan struct{}, s.cfg.MaxWorkers)
	var wg sync.WaitGroup
	for _, it := range req.Items {
		file, ok := job.File(it.FileID)
		if !ok {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(it convertItem, file *store.File) {
			defer wg.Done()
			defer func() { <-sem }()

			// Compress-only keeps the source format; resolve it per file.
			target := it.TargetFormat
			if target == convert.CompressTarget {
				resolved, ok := convert.ResolveCompress(file.SourceFormat)
				if !ok {
					job.SetError(file.ID, "compression not supported for "+file.SourceFormat)
					return
				}
				target = resolved
			}

			format, _ := convert.LookupOutput(target)
			outName := outputName(file.OriginalName, format.Ext)
			outPath := filepath.Join(job.Dir, "out", file.ID+format.Ext)

			err := convert.Convert(file.InputPath(), outPath, convert.Options{
				TargetFormat:  target,
				Quality:       it.Quality,
				MaxDimension:  it.MaxDimension,
				StripMetadata: it.StripMetadata,
			})
			if err != nil {
				job.SetError(file.ID, "conversion failed")
				return
			}
			info, statErr := os.Stat(outPath)
			var size int64
			if statErr == nil {
				size = info.Size()
			}
			job.SetConverted(file.ID, target, outName, outPath, size)
		}(it, file)
	}
	wg.Wait()

	// Originals are no longer needed once conversion is done.
	for _, f := range job.Files() {
		_ = os.Remove(f.InputPath())
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"jobId": job.ID,
		"files": job.Files(),
	})
}

type imagesToPDFRequest struct {
	Order         []string `json:"order"` // file IDs, in the desired page order
	Quality       int      `json:"quality"`
	MaxDimension  int      `json:"maxDimension"`
	StripMetadata bool     `json:"stripMetadata"`
}

// POST /api/jobs/{jobID}/images-to-pdf — combines the job's images into a single
// multi-page PDF (one image per page) in the requested order.
func (s *Server) handleImagesToPDF(w http.ResponseWriter, r *http.Request) {
	job, ok := s.store.Get(chi.URLParam(r, "jobID"))
	if !ok {
		writeErr(w, http.StatusNotFound, "job not found or expired")
		return
	}

	var req imagesToPDFRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	// Resolve the page order: explicit order first, otherwise upload order.
	var inputs []string
	if len(req.Order) > 0 {
		for _, id := range req.Order {
			if f, ok := job.File(id); ok {
				inputs = append(inputs, f.InputPath())
			}
		}
	} else {
		for _, f := range job.Files() {
			inputs = append(inputs, f.InputPath())
		}
	}
	if len(inputs) == 0 {
		writeErr(w, http.StatusBadRequest, "no images to combine")
		return
	}

	outPath := filepath.Join(job.Dir, "out", "pdf-"+uuid.NewString()+".pdf")
	err := convert.ImagesToPDF(inputs, outPath, convert.Options{
		Quality:       req.Quality,
		MaxDimension:  req.MaxDimension,
		StripMetadata: req.StripMetadata,
	})
	if err != nil {
		log.Printf("images-to-pdf: %v", err)
		writeErr(w, http.StatusInternalServerError, "could not build PDF")
		return
	}

	size := fileSize(outPath)
	name := fmt.Sprintf("revela-%d-images.pdf", len(inputs))
	job.AddResult(name, "pdf", outPath, size)

	for _, f := range job.Files() {
		_ = os.Remove(f.InputPath())
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobId": job.ID, "results": job.Results()})
}

type pdfToImagesRequest struct {
	Format        string `json:"format"`
	DPI           int    `json:"dpi"`
	Quality       int    `json:"quality"`
	MaxDimension  int    `json:"maxDimension"`
	StripMetadata bool   `json:"stripMetadata"`
}

// POST /api/jobs/{jobID}/pdf-to-images — renders every page of each uploaded PDF
// to an image in the requested format.
func (s *Server) handlePDFToImages(w http.ResponseWriter, r *http.Request) {
	job, ok := s.store.Get(chi.URLParam(r, "jobID"))
	if !ok {
		writeErr(w, http.StatusNotFound, "job not found or expired")
		return
	}

	var req pdfToImagesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if _, ok := convert.LookupOutput(req.Format); !ok {
		writeErr(w, http.StatusBadRequest, "unsupported target format: "+req.Format)
		return
	}
	dpi := clampDPI(req.DPI)

	produced := 0
	for _, f := range job.Files() {
		if f.SourceFormat != "pdf" {
			continue
		}
		subDir := filepath.Join(job.Dir, "out", uuid.NewString())
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			continue
		}
		base := strings.TrimSuffix(f.OriginalName, filepath.Ext(f.OriginalName))
		if base == "" {
			base = "page"
		}
		pages, err := convert.PDFToImages(f.InputPath(), subDir, base, convert.Options{
			TargetFormat:  req.Format,
			Quality:       req.Quality,
			MaxDimension:  req.MaxDimension,
			StripMetadata: req.StripMetadata,
		}, dpi)
		if err != nil {
			log.Printf("pdf-to-images: %v", err)
			continue
		}
		for _, p := range pages {
			job.AddResult(p.Name, req.Format, p.Path, p.Size)
			produced++
		}
	}

	if produced == 0 {
		writeErr(w, http.StatusBadRequest, "no PDF pages could be converted")
		return
	}

	for _, f := range job.Files() {
		_ = os.Remove(f.InputPath())
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobId": job.ID, "results": job.Results()})
}

// GET /api/jobs/{jobID}/results/{resultID}/download — streams a result and
// deletes it afterwards. Deletes the whole job once nothing is left to grab.
func (s *Server) handleResultDownload(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	job, ok := s.store.Get(jobID)
	if !ok {
		writeErr(w, http.StatusNotFound, "job not found or expired")
		return
	}
	res, ok := job.Result(chi.URLParam(r, "resultID"))
	if !ok || res.State != store.StateConverted || res.Path() == "" {
		writeErr(w, http.StatusNotFound, "result not available for download")
		return
	}

	f, err := os.Open(res.Path())
	if err != nil {
		writeErr(w, http.StatusGone, "result no longer available")
		return
	}
	w.Header().Set("Content-Type", resultMIME(res.Format))
	w.Header().Set("Content-Disposition", contentDisposition(res.Name))
	_, copyErr := io.Copy(w, f)
	_ = f.Close()
	if copyErr != nil {
		return
	}
	if empty := job.MarkResultDownloaded(res.ID); empty {
		s.store.Delete(jobID)
	}
}

// GET /api/jobs/{jobID}/results-zip — streams every result as a ZIP, then
// deletes the whole job.
func (s *Server) handleResultsZip(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	job, ok := s.store.Get(jobID)
	if !ok {
		writeErr(w, http.StatusNotFound, "job not found or expired")
		return
	}

	var ready []*store.Result
	for _, res := range job.Results() {
		if res.State == store.StateConverted && res.Path() != "" {
			ready = append(ready, res)
		}
	}
	if len(ready) == 0 {
		writeErr(w, http.StatusNotFound, "nothing to download")
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", contentDisposition("revela-images.zip"))

	zw := zip.NewWriter(w)
	used := map[string]int{}
	failed := false
	for _, res := range ready {
		entry, err := zw.Create(uniqueName(used, res.Name))
		if err != nil {
			failed = true
			break
		}
		src, err := os.Open(res.Path())
		if err != nil {
			continue
		}
		_, err = io.Copy(entry, src)
		_ = src.Close()
		if err != nil {
			failed = true
			break
		}
	}
	if err := zw.Close(); err != nil {
		failed = true
	}
	if !failed {
		s.store.Delete(jobID)
	}
}

// GET /api/jobs/{jobID}/files/{fileID}/download — streams a converted file and
// deletes it afterwards. Deletes the whole job once nothing is left to grab.
func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	job, ok := s.store.Get(jobID)
	if !ok {
		writeErr(w, http.StatusNotFound, "job not found or expired")
		return
	}
	file, ok := job.File(chi.URLParam(r, "fileID"))
	if !ok || file.State != store.StateConverted || file.OutputPath() == "" {
		writeErr(w, http.StatusNotFound, "file not available for download")
		return
	}

	f, err := os.Open(file.OutputPath())
	if err != nil {
		writeErr(w, http.StatusGone, "file no longer available")
		return
	}
	format, _ := convert.LookupOutput(file.TargetFormat)
	w.Header().Set("Content-Type", format.MIME)
	w.Header().Set("Content-Disposition", contentDisposition(file.OutputName))
	_, copyErr := io.Copy(w, f)
	_ = f.Close()
	if copyErr != nil {
		return // client went away; keep the file for a retry until the sweeper runs
	}

	if empty := job.MarkDownloaded(file.ID); empty {
		s.store.Delete(jobID)
	}
}

// GET /api/jobs/{jobID}/download-zip — streams every converted output as a ZIP,
// then deletes the whole job.
func (s *Server) handleZip(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	job, ok := s.store.Get(jobID)
	if !ok {
		writeErr(w, http.StatusNotFound, "job not found or expired")
		return
	}

	var ready []*store.File
	for _, f := range job.Files() {
		if f.State == store.StateConverted && f.OutputPath() != "" {
			ready = append(ready, f)
		}
	}
	if len(ready) == 0 {
		writeErr(w, http.StatusNotFound, "nothing to download")
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", contentDisposition("converted-images.zip"))

	zw := zip.NewWriter(w)
	used := map[string]int{}
	failed := false
	for _, f := range ready {
		name := uniqueName(used, f.OutputName)
		entry, err := zw.Create(name)
		if err != nil {
			failed = true
			break
		}
		src, err := os.Open(f.OutputPath())
		if err != nil {
			continue
		}
		_, err = io.Copy(entry, src)
		_ = src.Close()
		if err != nil {
			failed = true
			break
		}
	}
	if err := zw.Close(); err != nil {
		failed = true
	}

	// Only tear down the job if the archive streamed cleanly; otherwise leave it
	// for a retry (the sweeper will reclaim it later).
	if !failed {
		s.store.Delete(jobID)
	}
}

// ---- helpers ----

var errTooLarge = errors.New("file too large")

// streamToFile copies src to path, failing with errTooLarge if it exceeds max.
func streamToFile(src io.Reader, path string, max int64) (int64, error) {
	dst, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer dst.Close()
	// Read one extra byte so we can detect "over the limit" exactly at max.
	n, err := io.Copy(dst, io.LimitReader(src, max+1))
	if err != nil {
		return n, err
	}
	if n > max {
		return n, errTooLarge
	}
	return n, nil
}

// sanitizeName strips directory components from an uploaded filename.
func sanitizeName(name string) string {
	name = filepath.Base(filepath.FromSlash(name))
	name = strings.ReplaceAll(name, "\\", "")
	if name == "" || name == "." || name == ".." {
		return "image"
	}
	return name
}

// outputName swaps the original extension for the target format's extension.
func outputName(original, ext string) string {
	base := strings.TrimSuffix(original, filepath.Ext(original))
	if base == "" {
		base = "image"
	}
	return base + ext
}

// uniqueName de-duplicates names within a single ZIP archive.
func uniqueName(used map[string]int, name string) string {
	if used[name] == 0 {
		used[name]++
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	n := used[name]
	used[name]++
	return fmt.Sprintf("%s (%d)%s", base, n, ext)
}

// contentDisposition builds an attachment header that is safe for odd filenames.
func contentDisposition(name string) string {
	escaped := strings.ReplaceAll(name, "\"", "")
	return fmt.Sprintf("attachment; filename=%q", escaped)
}

// fileSize returns the size of a file, or 0 if it can't be stat'd.
func fileSize(path string) int64 {
	if info, err := os.Stat(path); err == nil {
		return info.Size()
	}
	return 0
}

// resultMIME returns the Content-Type for a result of the given format key.
func resultMIME(format string) string {
	if format == "pdf" {
		return "application/pdf"
	}
	if f, ok := convert.LookupOutput(format); ok {
		return f.MIME
	}
	return "application/octet-stream"
}

// clampDPI bounds the rasterisation DPI to a sane range, defaulting to 150.
func clampDPI(dpi int) int {
	switch {
	case dpi <= 0:
		return 150
	case dpi < 36:
		return 36
	case dpi > 600:
		return 600
	default:
		return dpi
	}
}
