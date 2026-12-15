package codec_test

import (
	"bytes"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Koded0214h/relic/backend/internal/codec"
	"github.com/Koded0214h/relic/backend/internal/codec/generic"
	"github.com/Koded0214h/relic/backend/internal/codec/jpg"
	"github.com/Koded0214h/relic/backend/internal/codec/raw"
	"github.com/Koded0214h/relic/backend/pkg/types"
)

// prodRegistry mirrors cmd/relic/main.go.
func prodRegistry() codec.Registry {
	return codec.NewRegistry(generic.New(), jpg.New(), raw.New())
}

// roundTrip archives data the way the job runner does, then restores it the
// way the download handler does (a fresh registry, dispatching on the recipe
// alone) and requires the exact original bytes back.
func roundTrip(t *testing.T, name string, data []byte) string {
	t.Helper()
	head := data
	if len(head) > 64*1024 {
		head = head[:64*1024]
	}
	f := types.File{Path: name, Size: int64(len(data)), Ext: strings.ToLower(filepath.Ext(name)), Head: head}

	var encoded bytes.Buffer
	rec, err := prodRegistry().EncodeVerified(f, bytes.NewReader(data), &encoded)
	if err != nil {
		t.Fatalf("%s: encode: %v", name, err)
	}

	var restored bytes.Buffer
	if err := prodRegistry().Decode(rec, bytes.NewReader(encoded.Bytes()), &restored); err != nil {
		t.Fatalf("%s: decode with codec %q: %v", name, rec.Codec, err)
	}
	if !bytes.Equal(data, restored.Bytes()) {
		t.Fatalf("%s: restored bytes differ from original (codec %q, %d in, %d out)",
			name, rec.Codec, len(data), restored.Len())
	}
	return rec.Codec
}

func sampleJPEG(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("../testdata/sample.jpg")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRoundTripEdgeCases(t *testing.T) {
	jpeg := sampleJPEG(t)
	rng := rand.New(rand.NewSource(1))
	noise := make([]byte, 1<<20)
	rng.Read(noise)

	// A TIFF-style container with a real JPEG inside, like a camera RAW.
	fakeRAW := append(append([]byte("II*\x00\x08\x00\x00\x00"), bytes.Repeat([]byte{0x7}, 4096)...), jpeg...)
	fakeRAW = append(fakeRAW, bytes.Repeat([]byte{0x9}, 8192)...)

	cases := map[string][]byte{
		"empty.jpg":          {},
		"empty.nef":          {},
		"empty.bin":          {},
		"one-byte.jpg":       {0xFF},
		"soi-only.jpg":       {0xFF, 0xD8},
		"noise.jpg":          append([]byte{0xFF, 0xD8}, noise...),
		"noise.cr2":          noise,
		"noise.heic":         noise,
		"text.txt":           []byte("hello relic\n"),
		"zeros-4MiB.mov":     make([]byte, 4<<20),
		"sample.jpg":         jpeg,
		"sample-twice.jpg":   append(append([]byte{}, jpeg...), jpeg...),
		"sample-garbage.jpg": append(append([]byte{}, jpeg...), "trailing garbage"...),
		"sample-as.nef":      jpeg,
		"sample-as.dng":      jpeg,
		"sample-as.arw":      jpeg,
		"camera-like.nef":    fakeRAW,
		"camera-like.cr2":    fakeRAW,
		"camera-like.dng":    fakeRAW,
		"camera-like.jpg":    fakeRAW,
		"UPPERCASE.JPG":      jpeg,
	}

	// Truncations and bit flips of a valid JPEG: damaged input must still
	// come back identical, never repaired, never rejected.
	for i := 1; i < 16; i++ {
		cases["truncated-"+string(rune('a'+i))+".jpg"] = jpeg[:len(jpeg)*i/16]
	}
	for i := 0; i < 40; i++ {
		b := append([]byte{}, jpeg...)
		b[rng.Intn(len(b))] ^= byte(1 << uint(rng.Intn(8)))
		cases["bitflip-"+string(rune('A'+i%26))+string(rune('a'+i/26))+".jpg"] = b
	}

	used := map[string]int{}
	for name, data := range cases {
		used[roundTrip(t, name, data)]++
	}
	t.Logf("codecs used across %d cases: %v", len(cases), used)
}

// Any drop-in real files under testdata/corpus must round-trip too.
func TestRoundTripRealCorpus(t *testing.T) {
	entries, _ := filepath.Glob("../../testdata/corpus/*")
	ran := 0
	for _, p := range entries {
		if strings.EqualFold(filepath.Base(p), "README.md") {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		codecName := roundTrip(t, filepath.Base(p), data)
		t.Logf("%-40s %9d bytes via %s", filepath.Base(p), len(data), codecName)
		ran++
	}
	if ran == 0 {
		t.Skip("no real files in backend/testdata/corpus (see README there)")
	}
}

func FuzzRoundTrip(f *testing.F) {
	jpeg, _ := os.ReadFile("../testdata/sample.jpg")
	f.Add(jpeg, ".jpg")
	f.Add(jpeg, ".nef")
	f.Add([]byte("II*\x00"), ".dng")
	f.Add([]byte{}, ".bin")
	f.Fuzz(func(t *testing.T, data []byte, ext string) {
		if len(ext) > 8 || strings.ContainsAny(ext, "/\\\x00") {
			t.Skip()
		}
		roundTrip(t, "fuzz"+ext, data)
	})
}

// lossyCodec claims every file and silently drops the last byte. The registry
// must catch it on write and fall back to the generic codec, so a codec bug
// can cost space but never data.
type lossyCodec struct{}

func (lossyCodec) Name() string              { return "lossy-test" }
func (lossyCodec) CanHandle(types.File) bool { return true }
func (lossyCodec) Encode(_ types.File, src io.Reader, dst io.Writer) (types.Recipe, error) {
	b, _ := io.ReadAll(src)
	if len(b) > 0 {
		b = b[:len(b)-1]
	}
	_, err := dst.Write(b)
	return types.Recipe{Codec: "lossy-test", Version: 1}, err
}
func (lossyCodec) Decode(_ types.Recipe, src io.Reader, dst io.Writer) error {
	_, err := io.Copy(dst, src)
	return err
}

func TestRegistryRejectsALossyCodec(t *testing.T) {
	reg := codec.NewRegistry(generic.New(), lossyCodec{})
	data := bytes.Repeat([]byte("precious "), 500)
	f := types.File{Path: "p.bin", Size: int64(len(data)), Ext: ".bin", Head: data[:64]}

	var encoded bytes.Buffer
	rec, err := reg.EncodeVerified(f, bytes.NewReader(data), &encoded)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Codec == "lossy-test" {
		t.Fatal("registry accepted a codec whose round-trip is not byte-identical")
	}
	var restored bytes.Buffer
	if err := reg.Decode(rec, bytes.NewReader(encoded.Bytes()), &restored); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, restored.Bytes()) {
		t.Fatal("restored bytes differ")
	}
}

// Without cjxl/djxl every JPEG and RAW silently takes the generic path, so the
// suite above would pass while the real codecs never ran. When the tools are
// present, require that they were used. CI sets RELIC_REQUIRE_JXL=1 so a
// missing install fails the build instead of skipping this test.
func TestRealCodecsAreExercised(t *testing.T) {
	_, errC := exec.LookPath("cjxl")
	_, errD := exec.LookPath("djxl")
	if errC != nil || errD != nil {
		if os.Getenv("RELIC_REQUIRE_JXL") == "1" {
			t.Fatal("cjxl/djxl not found but RELIC_REQUIRE_JXL=1")
		}
		t.Skip("cjxl/djxl not installed; JPEG and RAW use the generic codec here")
	}

	jpeg := sampleJPEG(t)
	if got := roundTrip(t, "sample.jpg", jpeg); got != jpg.Name {
		t.Errorf("sample.jpg used codec %q, want %q", got, jpg.Name)
	}

	fakeRAW := append(append([]byte("II*\x00\x08\x00\x00\x00"), bytes.Repeat([]byte{0x7}, 4096)...), jpeg...)
	fakeRAW = append(fakeRAW, bytes.Repeat([]byte{0x9}, 8192)...)
	if got := roundTrip(t, "camera-like.nef", fakeRAW); got != raw.Name {
		t.Errorf("camera-like.nef used codec %q, want %q", got, raw.Name)
	}
}
