package server_test

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/jpeg"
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
	"github.com/Koded0214h/relic/backend/internal/thumb"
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
	tc, err := thumb.NewCache(filepath.Join(dir, "thumbs"))
	if err != nil {
		t.Fatal(err)
	}
	archive.Init(job.NewRunner(st, reg), d, st, reg, tc)
	files.Init(d, st, reg, tc, dir)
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

// ---- library: list, search, paging, stats, thumbnails ----

func (a *app) archiveAll() {
	a.t.Helper()
	_, id := a.archive()
	a.wait(id)
}

type listOut struct {
	Files []struct {
		ID       string `json:"id"`
		Filename string `json:"filename"`
	} `json:"files"`
	Next string `json:"next"`
}

func (a *app) list(query string) listOut {
	a.t.Helper()
	rec := a.do("GET", "/api/files"+query, nil, "")
	if rec.Code != 200 {
		a.t.Fatalf("list %s: %d %s", query, rec.Code, rec.Body)
	}
	var out listOut
	json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func TestLibraryListsArchivedFilesNewestFirstAndPages(t *testing.T) {
	a := newApp(t)
	for _, n := range []string{"a.txt", "b.txt", "c.txt", "d.txt", "e.txt"} {
		a.upload(n, []byte("photo "+n))
	}
	a.archiveAll()

	var seen []string
	cursor := ""
	for page := 0; page < 10; page++ {
		q := "?limit=2"
		if cursor != "" {
			q += "&before=" + cursor
		}
		out := a.list(q)
		for _, f := range out.Files {
			seen = append(seen, f.Filename)
		}
		if out.Next == "" {
			break
		}
		cursor = out.Next
	}
	if len(seen) != 5 {
		t.Fatalf("paging returned %d files %v, want 5 with none repeated or missing", len(seen), seen)
	}
	uniq := map[string]bool{}
	for _, n := range seen {
		uniq[n] = true
	}
	if len(uniq) != 5 {
		t.Fatalf("a file repeated across pages: %v", seen)
	}
}

func TestLibrarySearchMatchesNameAndShoot(t *testing.T) {
	a := newApp(t)
	a.upload("beach_001.txt", []byte("one"))
	a.upload("market_002.txt", []byte("two"))
	a.archiveAll()
	if got := a.list("?q=beach").Files; len(got) != 1 || got[0].Filename != "beach_001.txt" {
		t.Fatalf("q=beach: %+v", got)
	}
	if got := a.list("?q=wedding").Files; len(got) != 2 { // the shoot is named "wedding"
		t.Fatalf("q=wedding should match by shoot name, got %d", len(got))
	}
	if got := a.list("?q=%25").Files; len(got) != 0 { // a literal % must not act as a wildcard
		t.Fatalf("q=%% matched %d files", len(got))
	}
}

func TestLibraryRejectsAForgedCursor(t *testing.T) {
	a := newApp(t)
	if rec := a.do("GET", "/api/files?before=garbage", nil, ""); rec.Code != 400 {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestLibraryNeverShowsAnotherUsersFiles(t *testing.T) {
	a := newApp(t)
	a.upload("private.txt", []byte("mine"))
	a.archiveAll()
	id := a.list("").Files[0].ID

	other, _ := user.Create(a.db, "eve@example.com", "another long password")
	sid, exp, _ := auth.CreateSession(a.db, other.ID)
	rec := httptest.NewRecorder()
	auth.SetCookie(rec, sid, exp, false)
	eve := *a
	eve.cookie = rec.Result().Cookies()[0]

	if got := eve.list("").Files; len(got) != 0 {
		t.Fatalf("eve sees %d of ada's files", len(got))
	}
	if r := eve.do("GET", "/api/files/"+id+"/thumbnail", nil, ""); r.Code != 404 {
		t.Fatalf("eve thumbnail: %d", r.Code)
	}
	if r := eve.do("GET", "/api/files/"+id+"/download", nil, ""); r.Code != 404 {
		t.Fatalf("eve download: %d", r.Code)
	}
	if r := eve.do("GET", "/api/stats", nil, ""); !strings.Contains(r.Body.String(), `"files_archived":0`) {
		t.Fatalf("eve stats leak: %s", r.Body)
	}
}

func TestStatsSplitsDuplicatesFromCompression(t *testing.T) {
	a := newApp(t)
	same := []byte(strings.Repeat("identical photo bytes ", 500))
	a.upload("one.txt", same)
	a.upload("copy.txt", same) // forwarded and re-saved: identical content
	a.upload("two.txt", []byte(strings.Repeat("different ", 500)))
	a.archiveAll()

	rec := a.do("GET", "/api/stats", nil, "")
	var out struct {
		Library struct {
			FilesArchived      int   `json:"files_archived"`
			DuplicateFiles     int   `json:"duplicate_files"`
			OriginalBytes      int64 `json:"original_bytes"`
			StoredBytes        int64 `json:"stored_bytes"`
			SavedBytes         int64 `json:"saved_bytes"`
			SavedByDuplicates  int64 `json:"saved_by_duplicates"`
			SavedByCompression int64 `json:"saved_by_compression"`
		} `json:"library"`
		Disk struct {
			Free int64 `json:"free_bytes"`
		} `json:"disk"`
	}
	json.Unmarshal(rec.Body.Bytes(), &out)
	l := out.Library
	if l.FilesArchived != 3 || l.DuplicateFiles != 1 {
		t.Fatalf("files/duplicates = %d/%d: %s", l.FilesArchived, l.DuplicateFiles, rec.Body)
	}
	if l.SavedByDuplicates != int64(len(same)) {
		t.Errorf("saved by duplicates = %d, want %d", l.SavedByDuplicates, len(same))
	}
	if l.SavedBytes != l.SavedByDuplicates+l.SavedByCompression || l.OriginalBytes-l.SavedBytes != l.StoredBytes {
		t.Errorf("numbers do not add up: %+v", l)
	}
	if out.Disk.Free <= 0 {
		t.Errorf("disk free not reported: %s", rec.Body)
	}
}

func jpegBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = byte(i * 7)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestThumbnailServedAtIngestAndCachedForOtherSizes(t *testing.T) {
	a := newApp(t)
	a.upload("pic.jpg", jpegBytes(t, 1600, 1000))
	a.archiveAll()
	id := a.list("").Files[0].ID

	// made during archiving, before anyone asked
	cached, _ := filepath.Glob(filepath.Join(a.dir, "thumbs", "*", "*-320.jpg"))
	if len(cached) != 1 {
		t.Fatalf("no ingest-time thumbnail on disk: %v", cached)
	}

	rec := a.do("GET", "/api/files/"+id+"/thumbnail", nil, "")
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("thumbnail: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	img, err := jpeg.Decode(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 320 || b.Dy() != 200 {
		t.Fatalf("thumbnail is %dx%d, want 320x200", b.Dx(), b.Dy())
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Error("thumbnail should be cacheable by the browser")
	}

	big := a.do("GET", "/api/files/"+id+"/thumbnail?size=1280", nil, "")
	if big.Code != 200 {
		t.Fatalf("size=1280: %d", big.Code)
	}
	if g, _ := filepath.Glob(filepath.Join(a.dir, "thumbs", "*", "*-1280.jpg")); len(g) != 1 {
		t.Fatal("1280 preview was not cached after first request")
	}
}

func TestThumbnailRefusesUnknownSizesAndUnsupportedTypes(t *testing.T) {
	a := newApp(t)
	a.upload("note.txt", original())
	a.upload("pic.jpg", jpegBytes(t, 400, 300))
	a.archiveAll()
	var txt, pic string
	for _, f := range a.list("").Files {
		if f.Filename == "note.txt" {
			txt = f.ID
		} else {
			pic = f.ID
		}
	}
	if r := a.do("GET", "/api/files/"+pic+"/thumbnail?size=77", nil, ""); r.Code != 400 {
		t.Errorf("size=77: %d, want 400", r.Code)
	}
	r := a.do("GET", "/api/files/"+txt+"/thumbnail", nil, "")
	if r.Code != 404 || !strings.Contains(r.Body.String(), "no_thumbnail") {
		t.Errorf("text file: %d %s, want 404 no_thumbnail", r.Code, r.Body)
	}
}

// Album cards on the library need, per shoot: how much is archived, what it
// costs on disk, and up to three photos for the cover.
func TestShootListCarriesAlbumCardData(t *testing.T) {
	a := newApp(t)
	a.upload("1.jpg", jpegBytes(t, 400, 300))
	a.upload("2.jpg", jpegBytes(t, 300, 400))
	a.upload("3.txt", original())
	a.upload("4.jpg", jpegBytes(t, 500, 500))
	a.archiveAll()

	rec := a.do("GET", "/api/shoots", nil, "")
	var out []struct {
		FileCount     int      `json:"file_count"`
		FilesArchived int      `json:"files_archived"`
		StoredSize    int64    `json:"stored_size"`
		CoverIDs      []string `json:"cover_ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out) != 1 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	s := out[0]
	if s.FileCount != 4 || s.FilesArchived != 4 || s.StoredSize <= 0 {
		t.Fatalf("counts: %+v", s)
	}
	if len(s.CoverIDs) != 3 {
		t.Fatalf("want 3 cover ids (images only), got %v", s.CoverIDs)
	}
	for _, id := range s.CoverIDs {
		if r := a.do("GET", "/api/files/"+id+"/thumbnail", nil, ""); r.Code != 200 {
			t.Fatalf("cover %s has no thumbnail: %d", id, r.Code)
		}
	}
}
