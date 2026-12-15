package files

import (
	"bytes"
	"errors"
	"net/http"
	"path"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/Koded0214h/relic/backend/internal/auth"
	"github.com/Koded0214h/relic/backend/internal/db"
	"github.com/Koded0214h/relic/backend/internal/disk"
	"github.com/Koded0214h/relic/backend/internal/httpx"
	"github.com/Koded0214h/relic/backend/internal/shoot"
	"github.com/Koded0214h/relic/backend/internal/thumb"
)

// list returns the signed-in user's archived files, newest first, one page at
// a time. Query: q (name or shoot), shoot (id), before (cursor), limit.
func list(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserID(r)
	qs := r.URL.Query()
	limit, _ := strconv.Atoi(qs.Get("limit"))

	items, next, err := db.ListLibrary(sqlDB, db.LibraryQuery{
		UserID:  userID,
		Query:   qs.Get("q"),
		ShootID: qs.Get("shoot"),
		Before:  qs.Get("before"),
		Limit:   limit,
	})
	if errors.Is(err, db.ErrBadCursor) {
		httpx.Error(w, http.StatusBadRequest, "bad_cursor", "invalid paging cursor")
		return
	} else if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server_error", "could not load library")
		return
	}
	if items == nil {
		items = []db.LibraryItem{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"files": items, "next": next})
}

// stats returns the dashboard numbers.
func stats(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserID(r)
	st, err := db.LibraryStats(sqlDB, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "server_error", "could not load stats")
		return
	}
	out := map[string]any{"library": st}
	if free, total, ok := disk.Free(dataDir); ok {
		out["disk"] = map[string]int64{"free_bytes": free, "total_bytes": total}
	}
	httpx.JSON(w, http.StatusOK, out)
}

// thumbnail serves a small JPEG preview. Previews are made at archive time;
// a missing one (older files, other sizes) is rebuilt from the verified
// original and cached.
func thumbnail(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserID(r)
	id := chi.URLParam(r, "fileID")

	size := thumb.DefaultSize
	if s := r.URL.Query().Get("size"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || !thumb.ValidSize(n) {
			httpx.Error(w, http.StatusBadRequest, "bad_size", "size must be one of 320, 1280")
			return
		}
		size = n
	}

	af, err := db.GetArchivedFile(sqlDB, id)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "file not found")
		return
	}
	if _, err := shoot.Get(sqlDB, af.ShootID, userID); err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "file not found")
		return
	}

	data, ok := thumbs.Get(af.Hash, size)
	if !ok {
		encoded, err := objStore.Get(af.Hash)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "store_error", "archived object missing")
			return
		}
		defer encoded.Close()
		var original bytes.Buffer
		if err := registry.Decode(af.Recipe, encoded, &original); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "decode_error", "restore failed")
			return
		}
		data, err = thumb.Make(original.Bytes(), path.Ext(af.Path), size)
		if errors.Is(err, thumb.ErrUnsupported) {
			httpx.Error(w, http.StatusNotFound, "no_thumbnail", "no preview for this file type")
			return
		} else if err != nil {
			httpx.Error(w, http.StatusUnprocessableEntity, "no_thumbnail", "could not make a preview")
			return
		}
		_ = thumbs.Put(af.Hash, size, data) // a cache miss next time is harmless
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	// The object behind a file id never changes, so the browser may keep this.
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}
