package db

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Koded0214h/relic/backend/internal/meta"
	"github.com/Koded0214h/relic/backend/pkg/types"
)

type ArchivedFile struct {
	ID				string
	ShootID			string
	Path			string
	OriginalSize	int64	
	Hash			string
	StoredSize		int64
	Recipe			types.Recipe
	OriginalSHA256	string // '' for rows archived before it was recorded
	ShootFileID		string
}

type FileStatus struct {
	FileID    		string
	Filename		string
	OriginalSize 	int64
	StoredSize		int64
	Codec			string
	Hash			string
	Archived		bool
	ArchivedID		string // id to pass to /files/{id}/download; '' until archived
}

// InsertArchiveFile records one archived file. path is the original filename.
func InsertArchiveFile(db *sql.DB, shootID, shootFileID, path string, originalSize, storedSize int64, hash, originalSHA256 string, recipe types.Recipe) (string, error) {
	id := uuid.NewString()
	params, err := json.Marshal(recipe.Params)
	if err != nil { return "", err }

	_, err = db.Exec(`
		INSERT INTO archived_files
			(id, shoot_id, shoot_file_id, path, original_size, hash, original_sha256, stored_size, codec, codec_version, codec_params, codec_blob)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, shootID, shootFileID, path, originalSize, hash, originalSHA256, storedSize, recipe.Codec, recipe.Version, string(params), recipe.Blob,
	)
	return id, err
}

func GetArchivedFile(db *sql.DB, id string) (ArchivedFile, error) {
	var af ArchivedFile
	var params string
	var blob []byte

	err := db.QueryRow(`
		SELECT id, shoot_id, shoot_file_id, path, original_size, hash, original_sha256, stored_size, codec, codec_version, codec_params, codec_blob
		FROM archived_files WHERE id = ?`, id,
	).Scan(&af.ID, &af.ShootID, &af.ShootFileID, &af.Path, &af.OriginalSize, &af.Hash, &af.OriginalSHA256, &af.StoredSize,
		&af.Recipe.Codec, &af.Recipe.Version, &params, &blob)

	if err != nil { return ArchivedFile{}, err }

	if params != "" {
		if err := json.Unmarshal([]byte(params), &af.Recipe.Params); err != nil {
			return ArchivedFile{}, err
		}
	}

	af.Recipe.Blob = blob
	return af, nil
}

// UpdateFileMetadata stores EXIF fields on an uploaded file's row.
func UpdateFileMetadata(db *sql.DB, shootFileID string, m meta.Metadata) error {
	if !m.Valid {
		return nil
	}
	_, err := db.Exec(
		`UPDATE shoot_files SET taken_at = ?, camera_make = ?, camera_model = ?, lens = ?,
		focal_length = ?, aperture = ?, shutter = ?, iso = ? WHERE id = ?`,
		m.TakenAt, m.CameraMake, m.CameraModel, m.Lens, m.FocalLength, m.Aperture, m.Shutter, m.ISO, shootFileID)
	return err
}

// ArchivedShootFileIDs returns which uploaded files of a shoot are already archived.
func ArchivedShootFileIDs(db *sql.DB, shootID string) (map[string]bool, error) {
	rows, err := db.Query(`SELECT shoot_file_id FROM archived_files WHERE shoot_id = ? AND shoot_file_id != ''`, shootID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}


func ListFileStatus(db *sql.DB, shootID string) ([]FileStatus, error) {
	rows, err := db.Query(`
		SELECT sf.id, sf.filename, sf.size,
		       COALESCE(af.stored_size, 0),
		       COALESCE(af.codec, ''),
		       COALESCE(af.hash, ''),
		       COALESCE(af.id, '')
		FROM shoot_files sf
		LEFT JOIN archived_files af ON af.shoot_file_id = sf.id
		WHERE sf.shoot_id = ?
		ORDER BY sf.created_at ASC`, shootID)
	
	if err != nil { return nil, err }
	defer rows.Close()

	var out []FileStatus
	for rows.Next() {
		var s FileStatus
		if err := rows.Scan(&s.FileID, &s.Filename, &s.OriginalSize, &s.StoredSize, &s.Codec, &s.Hash, &s.ArchivedID); err != nil {
			return nil, err
		}
		s.Archived = s.Hash != ""
		out = append(out, s)
	}

	return out, rows.Err()
}

func ListArchiveFiles(db *sql.DB, shootID string) ([]ArchivedFile, error) {
	rows, err := db.Query(`
		SELECT id, shoot_id, shoot_file_id, path, original_size, hash, original_sha256, stored_size, codec, codec_version, codec_params, codec_blob
		FROM archived_files WHERE shoot_id = ?`, shootID)	
	
	if err != nil { return nil, err }
	defer rows.Close()

	var out []ArchivedFile
	for rows.Next() {
		var af ArchivedFile
		var params string
		var blob []byte
		if err := rows.Scan(&af.ID, &af.ShootID, &af.ShootFileID, &af.Path, &af.OriginalSize, &af.Hash, &af.OriginalSHA256, &af.StoredSize,
			&af.Recipe.Codec, &af.Recipe.Version, &params, &blob); err != nil {
			return nil, err
		}
		if params != "" {
			json.Unmarshal([]byte(params), &af.Recipe.Params)
		}
		af.Recipe.Blob = blob
		out = append(out, af)
	}

	return out, rows.Err()
}
// LibraryItem is one archived file as the library grid shows it.
type LibraryItem struct {
	ID          string    `json:"id"` // archived file id: use with /files/{id}/...
	ShootID     string    `json:"shoot_id"`
	ShootName   string    `json:"shoot_name"`
	Filename    string    `json:"filename"`
	Size        int64     `json:"size"`
	StoredSize  int64     `json:"stored_size"`
	Codec       string    `json:"codec"`
	ArchivedAt  time.Time `json:"archived_at"`
	CameraModel string    `json:"camera_model,omitempty"`
}

// LibraryQuery filters and pages a user's archived files, newest first.
type LibraryQuery struct {
	UserID  string
	Query   string // substring of filename or shoot name
	ShootID string
	Before  string // cursor from a previous page
	Limit   int
}

// ListLibrary returns one page of the user's archived files and the cursor
// for the next page ("" when there are no more). Ordering is
// (archived_at DESC, id DESC), which is stable, so a cursor never skips or
// repeats a file even while new ones are being archived.
func ListLibrary(db *sql.DB, q LibraryQuery) ([]LibraryItem, string, error) {
	if q.Limit <= 0 || q.Limit > 200 {
		q.Limit = 60
	}
	where := []string{"s.user_id = ?"}
	args := []any{q.UserID}
	if q.ShootID != "" {
		where = append(where, "af.shoot_id = ?")
		args = append(args, q.ShootID)
	}
	if q.Query != "" {
		like := "%" + escapeLike(q.Query) + "%"
		where = append(where, `(af.path LIKE ? ESCAPE '\' OR s.name LIKE ? ESCAPE '\')`)
		args = append(args, like, like)
	}
	if q.Before != "" {
		raw, err := base64.RawURLEncoding.DecodeString(q.Before)
		ts, id, ok := strings.Cut(string(raw), "|")
		if err != nil || !ok {
			return nil, "", ErrBadCursor
		}
		where = append(where, "(af.created_at < ? OR (af.created_at = ? AND af.id < ?))")
		args = append(args, ts, ts, id)
	}
	args = append(args, q.Limit+1)

	rows, err := db.Query(`
		SELECT af.id, af.shoot_id, s.name, af.path, af.original_size, af.stored_size, af.codec,
		       strftime('%Y-%m-%d %H:%M:%S', af.created_at), COALESCE(sf.camera_model, '')
		FROM archived_files af
		JOIN shoots s ON s.id = af.shoot_id
		LEFT JOIN shoot_files sf ON sf.id = af.shoot_file_id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY af.created_at DESC, af.id DESC
		LIMIT ?`, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var out []LibraryItem
	var stamps []string
	for rows.Next() {
		var it LibraryItem
		var ts string
		if err := rows.Scan(&it.ID, &it.ShootID, &it.ShootName, &it.Filename, &it.Size, &it.StoredSize, &it.Codec, &ts, &it.CameraModel); err != nil {
			return nil, "", err
		}
		it.ArchivedAt, _ = time.Parse("2006-01-02 15:04:05", ts)
		out = append(out, it)
		stamps = append(stamps, ts)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > q.Limit {
		out = out[:q.Limit]
		next = base64.RawURLEncoding.EncodeToString([]byte(stamps[q.Limit-1] + "|" + out[q.Limit-1].ID))
	}
	return out, next, nil
}

var ErrBadCursor = errors.New("db: bad cursor")

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// Stats are the library-wide numbers the dashboard shows.
type Stats struct {
	FilesArchived int   `json:"files_archived"`
	OriginalBytes int64 `json:"original_bytes"`
	StoredBytes   int64 `json:"stored_bytes"` // unique objects on disk
	SavedBytes    int64 `json:"saved_bytes"`
	// SavedByDuplicates is the size of files that cost nothing because an
	// identical object was already stored; SavedByCompression is the rest.
	SavedByDuplicates  int64 `json:"saved_by_duplicates"`
	SavedByCompression int64 `json:"saved_by_compression"`
	DuplicateFiles     int   `json:"duplicate_files"`
}

// LibraryStats totals a user's archived files. A file is a duplicate when an
// earlier file of theirs already stored the same object (same hash).
func LibraryStats(db *sql.DB, userID string) (Stats, error) {
	rows, err := db.Query(`
		SELECT af.hash, af.original_size, af.stored_size
		FROM archived_files af JOIN shoots s ON s.id = af.shoot_id
		WHERE s.user_id = ?
		ORDER BY af.created_at, af.id`, userID)
	if err != nil {
		return Stats{}, err
	}
	defer rows.Close()

	var st Stats
	seen := map[string]bool{}
	for rows.Next() {
		var hash string
		var orig, stored int64
		if err := rows.Scan(&hash, &orig, &stored); err != nil {
			return Stats{}, err
		}
		st.FilesArchived++
		st.OriginalBytes += orig
		if seen[hash] {
			st.DuplicateFiles++
			st.SavedByDuplicates += orig
			continue
		}
		seen[hash] = true
		st.StoredBytes += stored
		if orig > stored {
			st.SavedByCompression += orig - stored
		}
	}
	st.SavedBytes = st.SavedByDuplicates + st.SavedByCompression
	return st, rows.Err()
}

// RecentFiles returns (id, filename) of a shoot's archived files, newest first.
func RecentFiles(db *sql.DB, shootID string, limit int) ([][2]string, error) {
	rows, err := db.Query(`SELECT id, path FROM archived_files WHERE shoot_id = ?
		ORDER BY created_at DESC, id DESC LIMIT ?`, shootID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var r [2]string
		if err := rows.Scan(&r[0], &r[1]); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
