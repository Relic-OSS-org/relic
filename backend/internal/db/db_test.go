package db

import (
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
