package store

import (
	"context"
	"log"
	"os"
	"time"
)

// Sweep removes jobs (in memory and on disk) older than ttl. It also deletes
// stray directories under the root that no longer have a job entry, which can
// happen after a restart since jobs are not persisted.
func (s *Store) Sweep(ttl time.Duration) int {
	cutoff := time.Now().Add(-ttl)
	removed := 0

	s.mu.RLock()
	var expired []string
	for id, job := range s.jobs {
		if job.CreatedAt.Before(cutoff) {
			expired = append(expired, id)
		}
	}
	s.mu.RUnlock()

	for _, id := range expired {
		s.Delete(id)
		removed++
	}

	// Clean up orphaned directories left over from a previous run.
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return removed
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, live := s.Get(e.Name()); live {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.RemoveAll(s.root + string(os.PathSeparator) + e.Name())
			removed++
		}
	}
	return removed
}

// RunSweeper sweeps every interval until ctx is cancelled.
func (s *Store) RunSweeper(ctx context.Context, ttl, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if n := s.Sweep(ttl); n > 0 {
				log.Printf("sweeper: removed %d expired job(s)", n)
			}
		}
	}
}
