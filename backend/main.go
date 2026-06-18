// Command backend runs the image-converter HTTP API.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/gabi-vuls/agentic-converter/backend/internal/convert"
	"github.com/gabi-vuls/agentic-converter/backend/internal/server"
	"github.com/gabi-vuls/agentic-converter/backend/internal/store"
)

func main() {
	cfg := loadConfig()

	convert.Startup()
	defer convert.Shutdown()

	st, err := store.New(cfg.dataDir)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go st.RunSweeper(ctx, cfg.fileTTL, cfg.sweepInterval)

	srv := server.New(st, server.Config{
		MaxFiles:    cfg.maxFiles,
		MaxFileSize: cfg.maxFileSize,
		MaxWorkers:  cfg.maxWorkers,
	})

	httpSrv := &http.Server{
		Addr:        ":" + cfg.port,
		Handler:     srv.Router(),
		ReadTimeout: 0, // large uploads may take a while
	}

	go func() {
		log.Printf("image-converter listening on :%s (data=%s, maxFiles=%d, maxFileSize=%dMB, ttl=%s, workers=%d)",
			cfg.port, cfg.dataDir, cfg.maxFiles, cfg.maxFileSize/(1024*1024), cfg.fileTTL, cfg.maxWorkers)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

type config struct {
	port          string
	dataDir       string
	maxFiles      int
	maxFileSize   int64
	maxWorkers    int
	fileTTL       time.Duration
	sweepInterval time.Duration
}

func loadConfig() config {
	return config{
		port:          env("PORT", "8080"),
		dataDir:       env("DATA_DIR", "/data"),
		maxFiles:      envInt("MAX_FILES", 100),
		maxFileSize:   int64(envInt("MAX_FILE_SIZE_MB", 50)) * 1024 * 1024,
		maxWorkers:    envInt("MAX_WORKERS", max(1, runtime.NumCPU())),
		fileTTL:       envDuration("FILE_TTL", time.Hour),
		sweepInterval: envDuration("SWEEP_INTERVAL", 5*time.Minute),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
