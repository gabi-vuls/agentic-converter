// Package server wires the HTTP API for the image converter.
package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/gabi-vuls/agentic-converter/backend/internal/store"
)

// Config holds request limits and conversion concurrency.
type Config struct {
	MaxFiles    int   // max images accepted per upload
	MaxFileSize int64 // max bytes per uploaded file
	MaxWorkers  int   // conversion worker pool size
}

// Server holds dependencies shared by the handlers.
type Server struct {
	store *store.Store
	cfg   Config
}

// New constructs a Server.
func New(st *store.Store, cfg Config) *Server {
	return &Server{store: st, cfg: cfg}
}

// Router builds the HTTP handler tree.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(cors)

	r.Route("/api", func(r chi.Router) {
		r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("ok"))
		})
		r.Get("/formats", s.handleFormats)
		r.Post("/upload", s.handleUpload)
		r.Route("/jobs/{jobID}", func(r chi.Router) {
			r.Post("/convert", s.handleConvert)
			r.Post("/images-to-pdf", s.handleImagesToPDF)
			r.Post("/pdf-to-images", s.handlePDFToImages)
			r.Get("/files/{fileID}/download", s.handleDownload)
			r.Get("/download-zip", s.handleZip)
			r.Get("/results/{resultID}/download", s.handleResultDownload)
			r.Get("/results-zip", s.handleResultsZip)
		})
	})
	return r
}

// cors allows the API to be called from a different origin (e.g. the Vite dev
// server). In production the frontend is same-origin behind nginx, so this is
// permissive by design for a personal, login-less tool.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
