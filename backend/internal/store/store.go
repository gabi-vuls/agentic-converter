// Package store keeps converter jobs in memory while their files live on disk
// under a per-job directory. There is no database: jobs are ephemeral and are
// removed on download or by the TTL sweeper.
package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

// FileState tracks a single file through its lifecycle.
type FileState string

const (
	StateUploaded   FileState = "uploaded"
	StateConverted  FileState = "converted"
	StateError      FileState = "error"
	StateDownloaded FileState = "downloaded"
)

// File is one uploaded image and its (optional) converted output.
type File struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"originalName"`
	SourceFormat string    `json:"sourceFormat"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	Size         int64     `json:"size"`
	State        FileState `json:"state"`

	// Populated after a successful conversion.
	TargetFormat string `json:"targetFormat,omitempty"`
	OutputName   string `json:"outputName,omitempty"`
	OutputSize   int64  `json:"outputSize,omitempty"`
	Error        string `json:"error,omitempty"`

	inputPath  string
	outputPath string
}

// InputPath returns the on-disk path of the uploaded original.
func (f *File) InputPath() string { return f.inputPath }

// OutputPath returns the on-disk path of the converted result (if any).
func (f *File) OutputPath() string { return f.outputPath }

// Result is a downloadable output that isn't tied 1:1 to an input file —
// e.g. a combined PDF, or one image per page from a PDF.
type Result struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Format string    `json:"format"`
	Size   int64     `json:"size"`
	State  FileState `json:"state"`

	path string
}

// Path returns the on-disk path of the result.
func (r *Result) Path() string { return r.path }

// Job groups the files uploaded together in one batch.
type Job struct {
	ID        string
	Dir       string
	CreatedAt time.Time

	mu          sync.Mutex
	files       map[string]*File
	order       []string // preserves upload order for stable listing
	results     map[string]*Result
	resultOrder []string
}

// Store owns all jobs and the root directory they live under.
type Store struct {
	root string
	mu   sync.RWMutex
	jobs map[string]*Job
}

// New creates a Store rooted at dir, creating the directory if needed.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	return &Store{root: dir, jobs: map[string]*Job{}}, nil
}

// CreateJob allocates a new job with its in/ and out/ directories.
func (s *Store) CreateJob() (*Job, error) {
	id := uuid.NewString()
	dir := filepath.Join(s.root, id)
	for _, sub := range []string{"in", "out"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return nil, err
		}
	}
	job := &Job{
		ID:        id,
		Dir:       dir,
		CreatedAt: time.Now(),
		files:     map[string]*File{},
		results:   map[string]*Result{},
	}
	s.mu.Lock()
	s.jobs[id] = job
	s.mu.Unlock()
	return job, nil
}

// Get returns a job by id.
func (s *Store) Get(id string) (*Job, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	return job, ok
}

// Delete removes a job from memory and deletes its directory from disk.
func (s *Store) Delete(id string) {
	s.mu.Lock()
	job, ok := s.jobs[id]
	delete(s.jobs, id)
	s.mu.Unlock()
	if ok {
		_ = os.RemoveAll(job.Dir)
	}
}

// Root is the base directory all jobs live under.
func (s *Store) Root() string { return s.root }

// AddFile registers an uploaded original under the job.
func (j *Job) AddFile(originalName, sourceFormat string, width, height int, size int64, inputPath string) *File {
	id := uuid.NewString()
	f := &File{
		ID:           id,
		OriginalName: originalName,
		SourceFormat: sourceFormat,
		Width:        width,
		Height:       height,
		Size:         size,
		State:        StateUploaded,
		inputPath:    inputPath,
	}
	j.mu.Lock()
	j.files[id] = f
	j.order = append(j.order, id)
	j.mu.Unlock()
	return f
}

// File returns a single file by id.
func (j *Job) File(id string) (*File, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	f, ok := j.files[id]
	return f, ok
}

// Files returns the job's files in upload order.
func (j *Job) Files() []*File {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]*File, 0, len(j.order))
	for _, id := range j.order {
		out = append(out, j.files[id])
	}
	return out
}

// SetConverted records a successful conversion result for a file. It is safe
// for concurrent use by the conversion worker pool.
func (j *Job) SetConverted(id, targetFormat, outputName, outputPath string, outputSize int64) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if f, ok := j.files[id]; ok {
		f.State = StateConverted
		f.TargetFormat = targetFormat
		f.OutputName = outputName
		f.OutputSize = outputSize
		f.outputPath = outputPath
		f.Error = ""
	}
}

// SetError records a failed conversion for a file.
func (j *Job) SetError(id, msg string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if f, ok := j.files[id]; ok {
		f.State = StateError
		f.Error = msg
	}
}

// MarkDownloaded deletes a file's converted output from disk and flips its
// state. It returns true if no converted outputs remain in the job.
func (j *Job) MarkDownloaded(id string) (empty bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if f, ok := j.files[id]; ok && f.State == StateConverted {
		if f.outputPath != "" {
			_ = os.Remove(f.outputPath)
		}
		f.outputPath = ""
		f.State = StateDownloaded
	}
	return j.noConvertedOutputs()
}

// AddResult registers a downloadable output not tied to a single input file.
func (j *Job) AddResult(name, format, path string, size int64) *Result {
	id := uuid.NewString()
	r := &Result{ID: id, Name: name, Format: format, Size: size, State: StateConverted, path: path}
	j.mu.Lock()
	j.results[id] = r
	j.resultOrder = append(j.resultOrder, id)
	j.mu.Unlock()
	return r
}

// Result returns a single result by id.
func (j *Job) Result(id string) (*Result, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	r, ok := j.results[id]
	return r, ok
}

// Results returns the job's results in creation order.
func (j *Job) Results() []*Result {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]*Result, 0, len(j.resultOrder))
	for _, id := range j.resultOrder {
		out = append(out, j.results[id])
	}
	return out
}

// MarkResultDownloaded deletes a result's file and flips its state, returning
// true if no converted outputs remain in the job.
func (j *Job) MarkResultDownloaded(id string) (empty bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if r, ok := j.results[id]; ok && r.State == StateConverted {
		if r.path != "" {
			_ = os.Remove(r.path)
		}
		r.path = ""
		r.State = StateDownloaded
	}
	return j.noConvertedOutputs()
}

// noConvertedOutputs reports whether nothing is left to download. Caller holds j.mu.
func (j *Job) noConvertedOutputs() bool {
	for _, f := range j.files {
		if f.State == StateConverted {
			return false
		}
	}
	for _, r := range j.results {
		if r.State == StateConverted {
			return false
		}
	}
	return true
}
