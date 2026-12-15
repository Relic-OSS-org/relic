package job

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/Koded0214h/relic/backend/internal/codec"
	"github.com/Koded0214h/relic/backend/internal/store"
	"github.com/Koded0214h/relic/backend/internal/thumb"
	"github.com/Koded0214h/relic/backend/pkg/types"
	"github.com/Koded0214h/relic/backend/internal/meta"
)


type State string

const (
	StateRunning State = "running"
	StateDone    State = "done"
	StateError   State = "error"
)

type Job struct {
	ID    string
	State State
	Done  int
	Total int
	Error string

	mu sync.Mutex
}

// Status is the lock-free, JSON-serializable view of a Job handed to readers.
type Status struct {
	ID    string `json:"id"`
	State State  `json:"state"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
	Error string `json:"error,omitempty"`
}

type Result struct {
	Path		string
	Hash 		string
	OriginalSHA256	string
	Thumb []byte // default-size preview, nil if the format has none
	Size		int64
	StoredSize	int64
	Recipe		types.Recipe
	Meta		meta.Metadata
}

func (j *Job) snapshot() Status {
	j.mu.Lock()
	defer j.mu.Unlock()
	return Status{
		ID:    j.ID,
		State: j.State,
		Done:  j.Done,
		Total: j.Total,
		Error: j.Error,
	}
}

type Runner struct {
	store    *store.Store
	registry codec.Registry

	mu   sync.Mutex
	jobs map[string]*Job
}

func NewRunner(s *store.Store, r codec.Registry) *Runner {
	return &Runner{store: s, registry: r, jobs: map[string]*Job{}}
}

// Start runs the job in the background. onFinish (optional) runs once the job
// is done or failed.
func (rn *Runner) Start(jobID string, paths []string, onResult func(Result), onFinish ...func()) *Job {
	j := &Job{ID: jobID, State: StateRunning, Total: len(paths)}

	rn.mu.Lock()
	rn.jobs[jobID] = j
	rn.mu.Unlock()

	go rn.run(j, paths, onResult, onFinish)
	return j
}

func (rn *Runner) Get(jobID string) (Status, bool) {
	rn.mu.Lock()
	j, ok := rn.jobs[jobID]
	rn.mu.Unlock()
	if !ok {
		return Status{}, false
	}
	return j.snapshot(), true
}

func (rn *Runner) run(j *Job, paths []string, onResult func(Result), onFinish []func()) {
	// Hooks run before the terminal state is published, so anything waiting
	// for done/error can immediately start the next job.
	finish := func() {
		for _, f := range onFinish {
			f()
		}
	}
	for _, p := range paths {
		res, err := rn.archiveOne(p)
		if err != nil {
			finish()
			j.mu.Lock()
			j.State = StateError
			j.Error = fmt.Sprintf("%s: %v", p, err)
			j.mu.Unlock()
			return
		}
		if onResult != nil {
			onResult(res)
		}
		j.mu.Lock()
		j.Done++
		j.mu.Unlock()

		// tiny yield so SSE polling sees intermediate states even on
		// very fast/small local test runs
		time.Sleep(5 * time.Millisecond)
	}

	finish()
	j.mu.Lock()
	j.State = StateDone
	j.mu.Unlock()

}


func (rn *Runner) archiveOne(path string) (Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return Result{}, fmt.Errorf("open: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return Result{}, fmt.Errorf("stat: %w", err)
	}

	// One read from the start of the file serves both the codec sniffing
	// (first 64 KiB) and EXIF extraction (first 256 KiB).
	buf := make([]byte, 256*1024)
	n, _ := io.ReadFull(f, buf)
	buf = buf[:n]
	head := buf[:min(n, 64*1024)]
	m := meta.Extract(buf)

	// Hash the original so every later restore can be proven identical.
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Result{}, fmt.Errorf("seek: %w", err)
	}
	oh := sha256.New()
	if _, err := io.Copy(oh, f); err != nil {
		return Result{}, fmt.Errorf("hash original: %w", err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Result{}, fmt.Errorf("seek: %w", err)
	}

	tf := types.File{
		Path: path,
		Size: info.Size(),
		Ext:  ext(path),
		Head: head,
	}

	// Encode into a temp buffer file so we can hash the *encoded*
	// bytes while streaming them into the store in one pass.
	tmp, err := os.CreateTemp("", "relic-encode-*")
	if err != nil {
		return Result{}, fmt.Errorf("temp: %w", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	recipe, err := rn.registry.EncodeVerified(tf, f, tmp)
	if err != nil {
		return Result{}, fmt.Errorf("encode: %w", err)
	}

	if _, err := tmp.Seek(0, 0); err != nil {
		return Result{}, fmt.Errorf("seek encoded: %w", err)
	}
	hash, storedSize, err := rn.store.Put(tmp)
	if err != nil {
		return Result{}, fmt.Errorf("store: %w", err)
	}

	// A preview is a convenience: failing to make one must never fail the archive.
	var preview []byte
	if info.Size() <= maxThumbSource {
		if _, err := f.Seek(0, io.SeekStart); err == nil {
			if all, err := io.ReadAll(f); err == nil {
				preview, _ = thumb.Make(all, ext(path), thumb.DefaultSize)
			}
		}
	}

	return Result{
		Thumb:      preview,
		Path:       path,
		Hash:       hash,
		OriginalSHA256: hex.EncodeToString(oh.Sum(nil)),
		Size:       info.Size(),
		StoredSize: storedSize,
		Recipe:     recipe,
		Meta:		m,
	}, nil
}

// maxThumbSource caps how large a file is read into memory for its preview;
// bigger files get theirs on first view instead.
const maxThumbSource = 256 << 20

func ext(path string) string {
	for i := len(path) - 1; i >= 0 && path[i] != '/'; i-- {
		if path[i] == '.' {
			return path[i:]
		}
	}
	return ""
}

