package server_test

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Koded0214h/relic/backend/internal/api/archive"
	authapi "github.com/Koded0214h/relic/backend/internal/api/auth"
	"github.com/Koded0214h/relic/backend/internal/api/files"
	"github.com/Koded0214h/relic/backend/internal/api/shoots"
	"github.com/Koded0214h/relic/backend/internal/auth"
	"github.com/Koded0214h/relic/backend/internal/codec"
	"github.com/Koded0214h/relic/backend/internal/codec/generic"
	"github.com/Koded0214h/relic/backend/internal/config"
	"github.com/Koded0214h/relic/backend/internal/db"
	"github.com/Koded0214h/relic/backend/internal/job"
	"github.com/Koded0214h/relic/backend/internal/server"
	"github.com/Koded0214h/relic/backend/internal/shoot"
	"github.com/Koded0214h/relic/backend/internal/store"
	"github.com/Koded0214h/relic/backend/internal/user"
)

type app struct {
	t      *testing.T
	h      http.Handler
	db     *sql.DB
	dir    string
	cookie *http.Cookie
	shoot  string
}

func newApp(t *testing.T) *app {
	t.Helper()
	dir := t.TempDir()
	d, err := db.Open(filepath.Join(dir, "relic.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	st, err := store.New(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	reg := codec.NewRegistry(generic.New())
	archive.Init(job.NewRunner(st, reg), d, st, reg)
	files.Init(d, st, reg)
	authapi.Init(d, false)
	shoots.Init(d, dir)

	u, err := user.Create(d, "ada@example.com", "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	sid, exp, err := auth.CreateSession(d, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	auth.SetCookie(rec, sid, exp, false)
	s, err := shoot.Create(d, u.ID, "wedding")
	if err != nil {
		t.Fatal(err)
	}
	return &app{t: t, h: server.New(config.Config{Env: "dev", CORSOrigin: "http://localhost:5173"}, d).Router,
		db: d, dir: dir, cookie: rec.Result().Cookies()[0], shoot: s.ID}
}

func (a *app) do(method, path string, body io.Reader, ctype string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	req.AddCookie(a.cookie)
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	return rec
}

func (a *app) upload(name string, data []byte) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("files", name)
	fw.Write(data)
	mw.Close()
	if rec := a.do("POST", "/api/shoots/"+a.shoot+"/files", &buf, mw.FormDataContentType()); rec.Code != 201 {
		a.t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
}

func (a *app) archive() (code int, jobID string) {
	rec := a.do("POST", "/api/shoots/"+a.shoot+"/archive", nil, "")
	var out map[string]string
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out["job_id"]
}

func (a *app) wait(jobID string) {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		rec := a.do("GET", "/api/jobs/"+jobID, nil, "")
		var s job.Status
		json.Unmarshal(rec.Body.Bytes(), &s)
		if s.State == job.StateDone {
			return
		}
		if s.State == job.StateError {
			a.t.Fatalf("job failed: %s", s.Error)
		}
		time.Sleep(10 * time.Millisecond)
	}
	a.t.Fatal("job timed out")
}

func (a *app) fileIDs() []string {
	rows, err := a.db.Query(`SELECT id FROM archived_files WHERE shoot_id = ?`, a.shoot)
	if err != nil {
		a.t.Fatal(err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return ids
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func original() []byte { return []byte(strings.Repeat("relic keeps every original exactly. ", 200)) }

func TestUploadArchiveDownloadIsByteIdentical(t *testing.T) {
	a := newApp(t)
	data := original()
	a.upload("IMG_0001.txt", data)
	code, id := a.archive()
	if code != 202 {
		t.Fatalf("archive: %d", code)
	}
	a.wait(id)

	ids := a.fileIDs()
	if len(ids) != 1 {
		t.Fatalf("want 1 archived file, got %d", len(ids))
	}
	rec := a.do("GET", "/api/files/"+ids[0]+"/download", nil, "")
	if rec.Code != 200 {
		t.Fatalf("download: %d %s", rec.Code, rec.Body)
	}
	if sum(rec.Body.Bytes()) != sum(data) {
		t.Fatal("downloaded bytes differ from the upload")
	}
	_, params, _ := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
	if params["filename"] != "IMG_0001.txt" {
		t.Errorf("download should be named after the original file, got %q", rec.Header().Get("Content-Disposition"))
	}
	if rec.Header().Get("X-Relic-Verified") != "original" {
		t.Errorf("download was not verified against the original: %q", rec.Header().Get("X-Relic-Verified"))
	}
}

func TestArchiveStoresOriginalHash(t *testing.T) {
	a := newApp(t)
	data := original()
	a.upload("a.txt", data)
	_, id := a.archive()
	a.wait(id)
	var got string
	if err := a.db.QueryRow(`SELECT original_sha256 FROM archived_files`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != sum(data) {
		t.Fatalf("stored original hash %q, want %q", got, sum(data))
	}
}

// If the decoded bytes are not what was uploaded, the download must fail
// loudly rather than serve a wrong file with a 200.
func TestDownloadRefusesWhenOriginalHashDoesNotMatch(t *testing.T) {
	a := newApp(t)
	a.upload("a.txt", original())
	_, id := a.archive()
	a.wait(id)
	if _, err := a.db.Exec(`UPDATE archived_files SET original_sha256 = ?`, strings.Repeat("0", 64)); err != nil {
		t.Fatal(err)
	}
	rec := a.do("GET", "/api/files/"+a.fileIDs()[0]+"/download", nil, "")
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "integrity_error") {
		t.Fatalf("want 500 integrity_error, got %d %s", rec.Code, rec.Body)
	}
	if rec.Body.Len() > 200 {
		t.Fatal("file bytes leaked into an error response")
	}
}

func TestVerifyCatchesDecodeThatNoLongerMatches(t *testing.T) {
	a := newApp(t)
	a.upload("a.txt", original())
	_, id := a.archive()
	a.wait(id)
	a.db.Exec(`UPDATE archived_files SET original_sha256 = ?`, strings.Repeat("0", 64))
	rec := a.do("POST", "/api/shoots/"+a.shoot+"/verify", nil, "")
	var out struct {
		Healthy   bool `json:"healthy"`
		Corrupted int  `json:"corrupted"`
	}
	json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Healthy || out.Corrupted != 1 {
		t.Fatalf("verify should flag the file, got %s", rec.Body)
	}
}

func TestStagingFileRemovedOnceArchived(t *testing.T) {
	a := newApp(t)
	a.upload("a.txt", original())
	staged, _ := filepath.Glob(filepath.Join(a.dir, "staging", "*"))
	if len(staged) != 1 {
		t.Fatalf("expected 1 staged file before archive, got %d", len(staged))
	}
	_, id := a.archive()
	a.wait(id)
	left, _ := filepath.Glob(filepath.Join(a.dir, "staging", "*"))
	if len(left) != 0 {
		t.Fatalf("staging not cleaned up: %v", left)
	}
}

func TestArchivingTwiceDoesNotDuplicate(t *testing.T) {
	a := newApp(t)
	a.upload("a.txt", original())
	_, id := a.archive()
	a.wait(id)
	code, _ := a.archive()
	if code == 202 {
		t.Fatal("second archive of a finished shoot should not start a job")
	}
	if n := len(a.fileIDs()); n != 1 {
		t.Fatalf("want 1 archived file, got %d", n)
	}
}

func TestEachArchiveRunGetsItsOwnJobID(t *testing.T) {
	a := newApp(t)
	a.upload("a.txt", original())
	_, first := a.archive()
	a.wait(first)
	a.upload("b.txt", []byte("second batch"))
	code, second := a.archive()
	if code != 202 || second == first {
		t.Fatalf("second run: code %d, ids %q / %q", code, first, second)
	}
	a.wait(second)
	if n := len(a.fileIDs()); n != 2 {
		t.Fatalf("want 2 archived files, got %d", n)
	}
}

// Uploads and live job streams must not be cut off by the 60 s API timeout.
func TestLongRoutesAreNotTimedOut(t *testing.T) {
	for _, p := range []struct{ method, path string }{
		{"POST", "/api/shoots/x/files"},
		{"GET", "/api/jobs/x/events"},
		{"GET", "/api/files/x/download"},
	} {
		if !server.LongRunning(p.method, p.path) {
			t.Errorf("%s %s should be exempt from the request timeout", p.method, p.path)
		}
	}
	if server.LongRunning("GET", "/api/shoots") {
		t.Error("ordinary routes keep the timeout")
	}
}

// The shoot page is what the UI reads to show progress and to link each file
// to its download, so it has to agree with what archiving wrote.
func TestShootDetailReportsArchivedFilesWithDownloadableIDs(t *testing.T) {
	a := newApp(t)
	data := original()
	a.upload("IMG_0001.txt", data)
	_, id := a.archive()
	a.wait(id)

	rec := a.do("GET", "/api/shoots/"+a.shoot, nil, "")
	var out struct {
		FilesTotal    int `json:"files_total"`
		FilesArchived int `json:"files_archived"`
		Files         []struct {
			Filename   string `json:"Filename"`
			Archived   bool   `json:"Archived"`
			ArchivedID string `json:"ArchivedID"`
		} `json:"files"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.FilesTotal != 1 || out.FilesArchived != 1 {
		t.Fatalf("want 1/1 archived, got %d/%d: %s", out.FilesArchived, out.FilesTotal, rec.Body)
	}
	if !out.Files[0].Archived || out.Files[0].ArchivedID == "" {
		t.Fatalf("file not reported as archived with a download id: %s", rec.Body)
	}
	dl := a.do("GET", "/api/files/"+out.Files[0].ArchivedID+"/download", nil, "")
	if dl.Code != 200 || sum(dl.Body.Bytes()) != sum(data) {
		t.Fatalf("id from the shoot page does not download the file: %d", dl.Code)
	}
}
