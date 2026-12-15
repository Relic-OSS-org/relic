package files

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/Koded0214h/relic/backend/internal/auth"
	"github.com/Koded0214h/relic/backend/internal/codec"
	"github.com/Koded0214h/relic/backend/internal/db"
	"github.com/Koded0214h/relic/backend/internal/httpx"
	"github.com/Koded0214h/relic/backend/internal/shoot"
	"github.com/Koded0214h/relic/backend/internal/store"
	"github.com/Koded0214h/relic/backend/internal/thumb"
)

var (
	sqlDB    *sql.DB
	objStore *store.Store
	registry codec.Registry
	thumbs   *thumb.Cache
	dataDir  string
)

func Init(database *sql.DB, s *store.Store, r codec.Registry, t *thumb.Cache, dir string) {
	sqlDB, objStore, registry, thumbs, dataDir = database, s, r, t, dir
}

func Mount(r chi.Router) {
	r.Get("/files", list)
	r.Get("/stats", stats)
	r.Get("/files/{fileID}/download", download)
	r.Get("/files/{fileID}/thumbnail", thumbnail)
}

func download(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserID(r)
	id := chi.URLParam(r, "fileID")

	af, err := db.GetArchivedFile(sqlDB, id)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "file not found")
		return
	}
	if _, err := shoot.Get(sqlDB, af.ShootID, userID); err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "file not found")
		return
	}

	encoded, err := objStore.Get(af.Hash)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "store_error", "archived object missing")
		return
	}
	defer encoded.Close()

	// Restore into a temp file, never straight to the client: if decode
	// fails or the stored object is corrupt we still owe a clean error
	// response, not a truncated 200. This is what makes the integrity
	// promise real.
	tmp, err := os.CreateTemp("", "relic-restore-*")
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server_error", "restore failed")
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	// Two checks, both before any byte reaches the client:
	//  1. af.Hash is the hash of the *encoded* object, so hashing the stream
	//     as the codec reads it proves the store still holds what was written.
	//  2. The decoded bytes must hash to the SHA-256 of the original upload,
	//     recorded at archive time. That is the end-to-end guarantee.
	// Rows archived before the original hash was recorded (empty value) can
	// only get check 1, and say so in X-Relic-Verified.
	encHash := sha256.New()
	origHash := sha256.New()
	if err := registry.Decode(af.Recipe, io.TeeReader(encoded, encHash), io.MultiWriter(tmp, origHash)); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "decode_error", "restore failed")
		return
	}
	// Drain any trailer so the whole object is covered by the hash.
	_, _ = io.Copy(io.Discard, io.TeeReader(encoded, encHash))
	if hex.EncodeToString(encHash.Sum(nil)) != af.Hash {
		httpx.Error(w, http.StatusInternalServerError, "integrity_error", "stored object failed verification")
		return
	}
	verified := "object-only"
	if af.OriginalSHA256 != "" {
		if hex.EncodeToString(origHash.Sum(nil)) != af.OriginalSHA256 {
			httpx.Error(w, http.StatusInternalServerError, "integrity_error", "restored file does not match the original")
			return
		}
		verified = "original"
	}

	size, err := tmp.Seek(0, io.SeekEnd)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server_error", "restore failed")
		return
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server_error", "restore failed")
		return
	}

	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": path.Base(af.Path)}))
	w.Header().Set("X-Relic-Verified", verified)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	_, _ = io.Copy(w, tmp)
}
