package db

import (
	"database/sql"
	"encoding/json"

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