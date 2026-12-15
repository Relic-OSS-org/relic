package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// ErrCorrupt is returned when an object's bytes do not hash to the
// hash in its store path.
var ErrCorrupt = fmt.Errorf("store: object corrupt")

// ErrMissing is returned when an object is not present in the store.
var ErrMissing = fmt.Errorf("store: object missing")

func validHash(hash string) bool {
	if len(hash) != 64 {
		return false
	}
	for _, c := range hash {
		if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f') {
			return false
		}
	}
	return true
}

// Verify recomputes the SHA-256 of the object at hash and compares it
// to hash. It returns ErrMissing if the object is absent and
// ErrCorrupt if the bytes do not match.
func (s *Store) Verify(hash string) error {
	if !validHash(hash) {
		return fmt.Errorf("store: verify %q: invalid hash", hash)
	}
	f, err := os.Open(s.path(hash))
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrMissing, hash)
		}
		return fmt.Errorf("store: verify %s: %w", hash, err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("store: verify %s: %w", hash, err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != hash {
		return fmt.Errorf("%w: %s hashes to %s", ErrCorrupt, hash, got)
	}
	return nil
}

// Replace atomically replaces the object at hash with the contents of
// src, but only if those contents hash to hash.
//
// This exists because Put returns early when a file already exists at
// the hash path, so Put can never repair a corrupt object that still
// sits at the right path. Replace streams src to a temp file in the
// destination directory, checks the digest against the expected hash,
// and only then renames the temp file over the destination. On any
// mismatch the existing file is left untouched.
func (s *Store) Replace(hash string, src io.Reader) error {
	if !validHash(hash) {
		return fmt.Errorf("store: replace %q: invalid hash", hash)
	}
	dst := s.path(hash)
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("store: replace %s: mkdir: %w", hash, err)
	}

	tmp, err := os.CreateTemp(dir, "tmp-repair-*")
	if err != nil {
		return fmt.Errorf("store: replace %s: temp file: %w", hash, err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), src); err != nil {
		tmp.Close()
		return fmt.Errorf("store: replace %s: write: %w", hash, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("store: replace %s: sync temp: %w", hash, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("store: replace %s: close temp: %w", hash, err)
	}

	if got := hex.EncodeToString(h.Sum(nil)); got != hash {
		return fmt.Errorf("%w: rebuilt bytes hash to %s, want %s; original left untouched", ErrCorrupt, got, hash)
	}

	if err := os.Rename(tmpPath, dst); err != nil {
		return fmt.Errorf("store: replace %s: commit: %w", hash, err)
	}
	syncDir(dir)
	return nil
}

// List returns the hashes of every object in the store, sorted. Parity
// manifests and shards live under _parity/ and are not objects.
func (s *Store) List() ([]string, error) {
	var hashes []string
	err := filepath.WalkDir(s.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if validHash(d.Name()) {
			hashes = append(hashes, d.Name())
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store: list: %w", err)
	}
	sort.Strings(hashes)
	return hashes, nil
}

func (s *Store) readObject(hash string) ([]byte, error) {
	r, err := s.Get(hash)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// writeFileAtomic writes data to dir/name via a temp file in dir plus
// rename, fsyncing the file (and best-effort the directory) so a crash
// cannot leave a half-written file at the final name.
func writeFileAtomic(dir, name string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, filepath.Join(dir, name)); err != nil {
		return err
	}
	syncDir(dir)
	return nil
}

func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		d.Close()
	}
}
