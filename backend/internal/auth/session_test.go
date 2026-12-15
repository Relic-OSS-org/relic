package auth_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Koded0214h/relic/backend/internal/auth"
	"github.com/Koded0214h/relic/backend/internal/db"
)

// While an archive job is writing, a signed-in user must stay signed in.
// A busy database is not a missing session.
func TestSessionLookupSurvivesAConcurrentWriter(t *testing.T) {
	d, err := db.Open(filepath.Join(t.TempDir(), "relic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := db.Migrate(d); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO users (id, email, password_hash) VALUES ('u', 'a@b.c', 'x')`); err != nil {
		t.Fatal(err)
	}
	sid, _, err := auth.CreateSession(d, "u")
	if err != nil {
		t.Fatal(err)
	}

	// A writer committing as fast as it can, like an archive job indexing files.
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			d.Exec(`INSERT INTO shoots (id, user_id, name) VALUES (?, 'u', 'busy')`, fmt.Sprint(i))
		}
	}()
	defer func() { close(stop); <-done }()

	for i := 0; i < 2000; i++ {
		if _, err := auth.UserIDFromSession(d, sid); err != nil {
			t.Fatalf("lookup %d during writes: %v", i, err)
		}
	}
}
