package archive

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Koded0214h/relic/backend/internal/auth"
	"github.com/Koded0214h/relic/backend/internal/codec"
	"github.com/Koded0214h/relic/backend/internal/db"
	"github.com/Koded0214h/relic/backend/internal/httpx"
	"github.com/Koded0214h/relic/backend/internal/job"
	"github.com/Koded0214h/relic/backend/internal/shoot"
	"github.com/Koded0214h/relic/backend/internal/store"
	"github.com/Koded0214h/relic/backend/internal/thumb"
)

var (
	thumbs   *thumb.Cache
	registry codec.Registry
	runner   *job.Runner
	sqlDB    *sql.DB
	objStore *store.Store
)

// Init wires the shared dependencies. Called once from main before Mount.
func Init(rn *job.Runner, database *sql.DB, s *store.Store, reg codec.Registry, t *thumb.Cache) {
	thumbs = t
	registry = reg
	runner = rn
	sqlDB = database
	objStore = s
}

func Mount(r chi.Router) {
	r.Post("/shoots/{shootID}/archive", startArchive)
	r.Post("/shoots/{shootID}/verify", verifyShoot)
	r.Get("/jobs/{jobID}", getJob)
	r.Get("/jobs/{jobID}/events", streamJob)
}

func startArchive(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserID(r)
	shootID := chi.URLParam(r, "shootID")

	s, err := shoot.Get(sqlDB, shootID, userID)
	if errors.Is(err, shoot.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "shoot not found")
		return
	} else if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server_error", "could not load shoot")
		return
	}

	files, err := shoot.ListFiles(sqlDB, s.ID)
	if err != nil || len(files) == 0 {
		httpx.Error(w, http.StatusBadRequest, "no_files", "shoot has no uploaded files")
		return
	}

	// Archiving is idempotent: files that already have an archive row are
	// skipped, so a retry after a crash or a double click never duplicates.
	done, err := db.ArchivedShootFileIDs(sqlDB, s.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server_error", "could not read archive state")
		return
	}
	var todo []shoot.File
	for _, f := range files {
		if !done[f.ID] {
			todo = append(todo, f)
		}
	}
	if len(todo) == 0 {
		httpx.Error(w, http.StatusConflict, "already_archived", "every file in this shoot is already archived")
		return
	}

	if !claimShoot(s.ID) {
		httpx.Error(w, http.StatusConflict, "in_progress", "this shoot is already being archived")
		return
	}

	paths := make([]string, len(todo))
	byPath := map[string]shoot.File{}
	for i, f := range todo {
		paths[i] = f.StagingPath
		byPath[f.StagingPath] = f
	}

	jobID := "job_" + uuid.NewString()

	runner.Start(jobID, paths, func(res job.Result) {
		f := byPath[res.Path]
		if _, err := db.InsertArchiveFile(sqlDB, s.ID, f.ID, f.Filename, res.Size, res.StoredSize, res.Hash, res.OriginalSHA256, res.Recipe); err != nil {
			// Keep the staged original: without an index row it is the only copy.
			log.Printf("index write failed for %s: %v", f.Filename, err)
			return
		}
		if len(res.Thumb) > 0 {
			if err := thumbs.Put(res.Hash, thumb.DefaultSize, res.Thumb); err != nil {
				log.Printf("thumbnail write failed for %s: %v", f.Filename, err)
			}
		}
		if err := db.UpdateFileMetadata(sqlDB, f.ID, res.Meta); err != nil {
			log.Printf("metadata write failed for %s: %v", f.Filename, err)
		}
		// The object store now holds a verified copy and the index points at
		// it, so the staged upload is redundant.
		if err := os.Remove(res.Path); err != nil && !os.IsNotExist(err) {
			log.Printf("could not remove staged file %s: %v", res.Path, err)
		}
	}, func() { releaseShoot(s.ID) })

	httpx.JSON(w, http.StatusAccepted, map[string]string{"job_id": jobID})
}

var (
	activeMu sync.Mutex
	active   = map[string]bool{}
)

// claimShoot marks a shoot as being archived; false if it already is.
func claimShoot(id string) bool {
	activeMu.Lock()
	defer activeMu.Unlock()
	if active[id] {
		return false
	}
	active[id] = true
	return true
}

func releaseShoot(id string) {
	activeMu.Lock()
	delete(active, id)
	activeMu.Unlock()
}

func getJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "jobID")
	j, ok := runner.Get(id)
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not_found", "job not found")
		return
	}
	httpx.JSON(w, http.StatusOK, j)
}

func streamJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "jobID")

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		httpx.Error(w, http.StatusInternalServerError, "no_stream", "streaming unsupported")
		return
	}

	for {
		select {
		case <-r.Context().Done():
			return
		default:
		}

		j, ok := runner.Get(id)
		if !ok {
			return
		}

		b, _ := json.Marshal(j)
		w.Write([]byte("data: "))
		w.Write(b)
		w.Write([]byte("\n\n"))
		flusher.Flush()

		if j.State == job.StateDone || j.State == job.StateError {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

type verifyResult struct {
	FileID string `json:"file_id"`
	Path   string `json:"path"`
	OK     bool   `json:"ok"`
	Error  string `json:"error,omitempty"`
}

func verifyShoot(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserID(r)
	shootID := chi.URLParam(r, "shootID")

	if _, err := shoot.Get(sqlDB, shootID, userID); err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "shoot not found")
		return
	}

	files, err := db.ListArchiveFiles(sqlDB, shootID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server_error", "could not load shoot")
		return
	}

	results := make([]verifyResult, 0, len(files))
	corrupted := 0

	for _, af := range files {
		res := verifyResult{FileID: af.ID, Path: af.Path}
		obj, err := objStore.Get(af.Hash)
		if err != nil {
			res.Error = "object missing from store"
			results = append(results, res)
			corrupted++
			continue
		}

		h := sha256.New()
		_, err = io.Copy(h, obj)
		obj.Close()
		if err != nil {
			res.Error = "read error: " + err.Error()
			results = append(results, res)
			corrupted++
			continue
		}

		if hex.EncodeToString(h.Sum(nil)) != af.Hash {
			res.Error = "hash mismatch -- object corrupted"
			corrupted++
		} else if err := checkRestoresToOriginal(af); err != nil {
			res.Error = err.Error()
			corrupted++
		} else {
			res.OK = true
		}
		results = append(results, res)
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"files_checked": len(files),
		"corrupted":     corrupted,
		"healthy":       corrupted == 0,
		"results":       results,
	})
}

// checkRestoresToOriginal decodes the archived object and compares the result
// with the SHA-256 recorded from the upload. Files archived before that hash
// was recorded can only be checked at the object level.
func checkRestoresToOriginal(af db.ArchivedFile) error {
	if af.OriginalSHA256 == "" {
		return nil
	}
	obj, err := objStore.Get(af.Hash)
	if err != nil {
		return errors.New("object missing from store")
	}
	defer obj.Close()
	h := sha256.New()
	if err := registry.Decode(af.Recipe, obj, h); err != nil {
		return errors.New("restore failed: " + err.Error())
	}
	if hex.EncodeToString(h.Sum(nil)) != af.OriginalSHA256 {
		return errors.New("restored file does not match the original")
	}
	return nil
}
