package db

import (
	"time"

	"github.com/Koded0214h/relic/backend/internal/meta"
	"path/filepath"
	"testing"
)

// The server runs Migrate on every start. A restart must not fail.
func TestMigrateTwice(t *testing.T) {
	d, err := Open(filepath.Join(t.TempDir(), "relic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for i := 1; i <= 2; i++ {
		if err := Migrate(d); err != nil {
			t.Fatalf("boot %d: %v", i, err)
		}
	}
}

// A database made before migration tracking existed already has the 005
// columns. Booting it must adopt it, not fail.
func TestMigrateAdoptsLegacyDatabase(t *testing.T) {
	d, err := Open(filepath.Join(t.TempDir(), "relic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`DROP TABLE schema_migrations`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(d); err != nil {
		t.Fatalf("legacy boot: %v", err)
	}
}

func TestUpdateFileMetadataWritesTheRow(t *testing.T) {
	d, err := Open(filepath.Join(t.TempDir(), "relic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO users (id, email, password_hash) VALUES ('u', 'a@b.c', 'x')`,
		`INSERT INTO shoots (id, user_id, name) VALUES ('s', 'u', 'n')`,
		`INSERT INTO shoot_files (id, shoot_id, filename, size, staging_path) VALUES ('f', 's', 'a.jpg', 1, '/x')`,
	} {
		if _, err := d.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	m := meta.Metadata{Valid: true, TakenAt: time.Date(2026, 3, 14, 9, 0, 0, 0, time.UTC),
		CameraMake: "NIKON", CameraModel: "D850", Lens: "50mm", FocalLength: "50mm", Aperture: "f/1.8", Shutter: "1/200", ISO: 400}
	if err := UpdateFileMetadata(d, "f", m); err != nil {
		t.Fatal(err)
	}
	var model, lens, aperture string
	var iso int
	if err := d.QueryRow(`SELECT camera_model, lens, aperture, iso FROM shoot_files WHERE id='f'`).Scan(&model, &lens, &aperture, &iso); err != nil {
		t.Fatal(err)
	}
	if model != "D850" || lens != "50mm" || aperture != "f/1.8" || iso != 400 {
		t.Fatalf("row = %q %q %q %d", model, lens, aperture, iso)
	}
}

func TestMigrationBackfillsShootFileIDForLegacyRows(t *testing.T) {
	d, err := Open(filepath.Join(t.TempDir(), "relic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO users (id, email, password_hash) VALUES ('u', 'a@b.c', 'x')`,
		`INSERT INTO shoots (id, user_id, name) VALUES ('s', 'u', 'n')`,
		`INSERT INTO shoot_files (id, shoot_id, filename, size, staging_path) VALUES ('f', 's', 'a.jpg', 1, '/staging/uuid.jpg')`,
		// a row as the old code wrote it: path is the staging path, no shoot_file_id
		`INSERT INTO archived_files (id, shoot_id, path, original_size, hash, stored_size, codec, codec_version)
		 VALUES ('a', 's', '/staging/uuid.jpg', 1, 'h', 1, 'generic', 1)`,
		`DELETE FROM schema_migrations WHERE name = '007_backfill_shoot_file_id.sql'`,
	} {
		if _, err := d.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := Migrate(d); err != nil {
		t.Fatal(err)
	}
	var got string
	d.QueryRow(`SELECT shoot_file_id FROM archived_files WHERE id='a'`).Scan(&got)
	if got != "f" {
		t.Fatalf("shoot_file_id = %q, want f", got)
	}
}
