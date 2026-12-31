// internal/store/parity_test.go
package store_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/Koded0214h/relic/backend/internal/store"
)

func newStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func objectPath(t *testing.T, root, hash string) string {
	t.Helper()
	var found string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == hash {
			found = path
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == "" {
		t.Fatalf("object %s not found under %s", hash, root)
	}
	return found
}

func putAll(t *testing.T, s *store.Store, payloads [][]byte) []string {
	t.Helper()
	hashes := make([]string, len(payloads))
	for i, p := range payloads {
		h, _, err := s.Put(bytes.NewReader(p))
		if err != nil {
			t.Fatal(err)
		}
		hashes[i] = h
	}
	return hashes
}

func getAll(t *testing.T, s *store.Store, hashes []string) [][]byte {
	t.Helper()
	out := make([][]byte, len(hashes))
	for i, h := range hashes {
		r, err := s.Get(h)
		if err != nil {
			t.Fatal(err)
		}
		out[i], err = io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func corruptObject(t *testing.T, root, hash string) {
	t.Helper()
	p := objectPath(t, root, hash)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		b = []byte{0xFF}
	} else {
		b[0] ^= 0xFF
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReplaceVerifiesHashBeforeInstalling(t *testing.T) {
	s, dir := newStore(t)
	data := []byte("original bytes")
	hash, _, err := s.Put(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	corruptObject(t, dir, hash)

	// Wrong rebuilt bytes must be refused and leave the (corrupt)
	// file untouched, not silently install at the hash path.
	wrong := []byte("not the original")
	if err := s.Replace(hash, bytes.NewReader(wrong)); !errors.Is(err, store.ErrCorrupt) {
		t.Fatalf("Replace wrong bytes: err = %v, want ErrCorrupt", err)
	}
	got, err := os.ReadFile(objectPath(t, dir, hash))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(got, wrong) {
		t.Fatal("wrong bytes were installed")
	}
	if err := s.Verify(hash); !errors.Is(err, store.ErrCorrupt) {
		t.Fatalf("Verify after failed Replace: err = %v, want ErrCorrupt", err)
	}

	// Correct bytes replace the corrupt file atomically.
	if err := s.Replace(hash, bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(hash); err != nil {
		t.Fatalf("Verify after Replace: %v", err)
	}

	if err := s.Replace("../escape", bytes.NewReader(data)); err == nil {
		t.Fatal("Replace accepted a non-hash path")
	}
}

func TestParityRepairsCorruptAndMissing(t *testing.T) {
	s, dir := newStore(t)
	rng := rand.New(rand.NewPCG(1, 2))
	big := make([]byte, 10000)
	for i := range big {
		big[i] = byte(rng.Uint32())
	}
	payloads := [][]byte{
		{}, // empty member: padded to shard size, truncated on repair
		[]byte("a"),
		[]byte("another photo's encoded bytes"),
		big,
		[]byte("last one here"),
	}
	hashes := putAll(t, s, payloads)

	if _, err := s.CreateParity(hashes, 2); err != nil {
		t.Fatal(err)
	}
	// Exactly m=2 erasures: hashes[0] corrupt, hashes[1] missing.
	corruptObject(t, dir, hashes[0]) // empty -> becomes 1 wrong byte
	if err := os.Remove(objectPath(t, dir, hashes[1])); err != nil {
		t.Fatal(err)
	}

	// Dry run reports what would change and writes nothing.
	report, err := s.VerifyAndRepair(false)
	if err != nil {
		t.Fatal(err)
	}
	if report.Groups != 1 || len(report.WouldRepair) != 2 || len(report.Repaired) != 0 {
		t.Fatalf("dry-run report = %+v", report)
	}
	if s.Has(hashes[1]) {
		t.Fatal("dry run recreated a missing object")
	}
	if err := s.Verify(hashes[0]); !errors.Is(err, store.ErrCorrupt) {
		t.Fatalf("dry run fixed corruption: Verify err = %v", err)
	}

	report, err = s.VerifyAndRepair(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Repaired) != 2 || len(report.Unrecoverable) != 0 {
		t.Fatalf("repair report = %+v", report)
	}
	got := getAll(t, s, hashes)
	for i := range payloads {
		if !bytes.Equal(got[i], payloads[i]) {
			t.Fatalf("member %d mismatch after repair (len %d != %d)", i, len(got[i]), len(payloads[i]))
		}
	}
}

func TestParityRepairAtErasureLimit(t *testing.T) {
	s, dir := newStore(t)
	payloads := [][]byte{
		[]byte("group member zero"),
		[]byte("group member one is longer"),
		[]byte("two"),
		[]byte("three three three"),
	}
	hashes := putAll(t, s, payloads)
	if _, err := s.CreateParity(hashes, 2); err != nil {
		t.Fatal(err)
	}
	// Two erasures with m=2: the most the scheme promises.
	corruptObject(t, dir, hashes[0])
	if err := os.Remove(objectPath(t, dir, hashes[2])); err != nil {
		t.Fatal(err)
	}
	report, err := s.VerifyAndRepair(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Repaired) != 2 || len(report.Unrecoverable) != 0 {
		t.Fatalf("report = %+v", report)
	}
	got := getAll(t, s, hashes)
	for i := range payloads {
		if !bytes.Equal(got[i], payloads[i]) {
			t.Fatalf("member %d mismatch", i)
		}
	}
}

func TestParityUnrecoverableBeyondLimit(t *testing.T) {
	s, dir := newStore(t)
	payloads := [][]byte{
		[]byte("member zero"), []byte("member one"),
		[]byte("member two"), []byte("member three"),
	}
	hashes := putAll(t, s, payloads)
	if _, err := s.CreateParity(hashes, 1); err != nil {
		t.Fatal(err)
	}
	// 2 erasures with m=1: unrecoverable, and repair must not guess.
	corruptObject(t, dir, hashes[1])
	if err := os.Remove(objectPath(t, dir, hashes[3])); err != nil {
		t.Fatal(err)
	}
	report, err := s.VerifyAndRepair(true)
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(report.Unrecoverable)
	want := []string{hashes[1], hashes[3]}
	sort.Strings(want)
	if len(report.Unrecoverable) != 2 || report.Unrecoverable[0] != want[0] || report.Unrecoverable[1] != want[1] {
		t.Fatalf("unrecoverable = %v, want %v", report.Unrecoverable, want)
	}
	if len(report.Repaired) != 0 {
		t.Fatalf("repaired = %v, want none", report.Repaired)
	}
	if err := s.Verify(hashes[1]); !errors.Is(err, store.ErrCorrupt) {
		t.Fatalf("corrupt member was modified: err = %v", err)
	}
	if s.Has(hashes[3]) {
		t.Fatal("missing member was fabricated")
	}
}

func TestParityShardCorruptionIsRegenerated(t *testing.T) {
	s, dir := newStore(t)
	payloads := [][]byte{[]byte("alpha"), []byte("beta gamma"), []byte("delta")}
	hashes := putAll(t, s, payloads)
	g, err := s.CreateParity(hashes, 2)
	if err != nil {
		t.Fatal(err)
	}
	shard := filepath.Join(s.ParityDir(), g.ID+".p0")
	b, err := os.ReadFile(shard)
	if err != nil {
		t.Fatal(err)
	}
	orig := append([]byte(nil), b...)
	if len(b) == 0 {
		t.Fatal("empty parity shard")
	}
	b[0] ^= 0xFF
	if err := os.WriteFile(shard, b, 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := s.VerifyAndRepair(false)
	if err != nil {
		t.Fatal(err)
	}
	if report.ParityBroken != 1 || report.ParityRepaired != 0 {
		t.Fatalf("dry-run report = %+v", report)
	}

	report, err = s.VerifyAndRepair(true)
	if err != nil {
		t.Fatal(err)
	}
	if report.ParityRepaired < 1 || len(report.Repaired) != 0 {
		t.Fatalf("repair report = %+v", report)
	}
	after, err := os.ReadFile(shard)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, orig) {
		t.Fatal("parity shard not regenerated to original bytes")
	}
	// Data was never touched.
	got := getAll(t, s, hashes)
	for i := range payloads {
		if !bytes.Equal(got[i], payloads[i]) {
			t.Fatalf("member %d changed", i)
		}
	}
	_ = dir
}

func TestCreateParityRejectsCorruptMember(t *testing.T) {
	s, dir := newStore(t)
	hashes := putAll(t, s, [][]byte{[]byte("good"), []byte("bad soon")})
	corruptObject(t, dir, hashes[1])
	if _, err := s.CreateParity(hashes, 1); !errors.Is(err, store.ErrCorrupt) {
		t.Fatalf("CreateParity err = %v, want ErrCorrupt", err)
	}
	groups, err := s.ParityGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 0 {
		t.Fatalf("parity written from corrupt data: %v groups", len(groups))
	}
}

func TestCreateParityForAllProtectsOnlyUngrouped(t *testing.T) {
	s, _ := newStore(t)
	putAll(t, s, [][]byte{[]byte("one"), []byte("two"), []byte("three")})
	created, err := s.CreateParityForAll(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(created) != 2 { // 2 + 1
		t.Fatalf("created %d groups, want 2", len(created))
	}
	again, err := s.CreateParityForAll(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("second pass created %d groups, want 0", len(again))
	}
	// Healthy store verifies clean.
	report, err := s.VerifyAndRepair(false)
	if err != nil {
		t.Fatal(err)
	}
	if report.Groups != 2 || report.OK != 2 || report.HasProblems() {
		t.Fatalf("healthy report = %+v", report)
	}
}

func TestVerifyMissingAndCorrupt(t *testing.T) {
	s, dir := newStore(t)
	hash, _, err := s.Put(bytes.NewReader([]byte("check me")))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(hash); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("check me"))
	if hex.EncodeToString(sum[:]) != hash {
		t.Fatal("store hash is not sha256 of contents")
	}
	corruptObject(t, dir, hash)
	if err := s.Verify(hash); !errors.Is(err, store.ErrCorrupt) {
		t.Fatalf("err = %v, want ErrCorrupt", err)
	}
	if err := os.Remove(objectPath(t, dir, hash)); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(hash); !errors.Is(err, store.ErrMissing) {
		t.Fatalf("err = %v, want ErrMissing", err)
	}
}


func TestCreateParityForAllGroupsBySize(t *testing.T) {
	s, _ := newStore(t)
	var totalData int64
	// 64 objects ranging linearly from 2 KB to 12 KB, stored in hash-shuffled order.
	for i := 0; i < 64; i++ {
		sz := 2048 + (i*10240)/63
		buf := make([]byte, sz)
		for j := range buf {
			buf[j] = byte((i*31 + j*17) & 0xff)
		}
		if _, _, err := s.Put(bytes.NewReader(buf)); err != nil {
			t.Fatal(err)
		}
		totalData += int64(sz)
	}

	groups, err := s.CreateParityForAll(store.DefaultGroupSize, store.DefaultParityCount)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 8 {
		t.Fatalf("created %d groups, want 8", len(groups))
	}
	var totalParity int64
	var prevMax int64
	for idx, g := range groups {
		var minSize, maxSize int64 = g.Members[0].Size, g.Members[0].Size
		for _, m := range g.Members[1:] {
			if m.Size < minSize {
				minSize = m.Size
			}
			if m.Size > maxSize {
				maxSize = m.Size
			}
		}
		if idx > 0 && minSize < prevMax {
			t.Fatalf("group %d min size %d < previous group max size %d (not sorted by size)", idx, minSize, prevMax)
		}
		prevMax = maxSize
		for _, p := range g.Parity {
			totalParity += p.Size
		}
	}
	overhead := float64(totalParity) / float64(totalData)
	// Sorting by size keeps 8+2 parity overhead near 25% (~27%), vs >40% in hash order.
	if overhead > 0.30 {
		t.Fatalf("mixed-size parity overhead = %.1f%%, want <= 30%%", overhead*100)
	}
}
