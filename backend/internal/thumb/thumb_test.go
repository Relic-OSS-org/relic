package thumb

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/Koded0214h/relic/backend/internal/meta/metatest"
)

// photo is w x h: left half red, right half blue.
func photo(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < w/2 {
				img.Set(x, y, color.RGBA{255, 0, 0, 255})
			} else {
				img.Set(x, y, color.RGBA{0, 0, 255, 255})
			}
		}
	}
	return img
}

func encodeJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func decode(t *testing.T, b []byte) image.Image {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func isRed(c color.Color) bool  { r, _, b, _ := c.RGBA(); return r > 0xC000 && b < 0x4000 }
func isBlue(c color.Color) bool { r, _, b, _ := c.RGBA(); return b > 0xC000 && r < 0x4000 }

func TestMakeShrinksToTheLongestEdge(t *testing.T) {
	out, err := Make(encodeJPEG(t, photo(2000, 1000)), ".jpg", 320)
	if err != nil {
		t.Fatal(err)
	}
	b := decode(t, out).Bounds()
	if b.Dx() != 320 || b.Dy() != 160 {
		t.Fatalf("got %dx%d, want 320x160", b.Dx(), b.Dy())
	}
}

func TestMakeNeverEnlarges(t *testing.T) {
	out, err := Make(encodeJPEG(t, photo(100, 50)), ".jpg", 320)
	if err != nil {
		t.Fatal(err)
	}
	if b := decode(t, out).Bounds(); b.Dx() != 100 || b.Dy() != 50 {
		t.Fatalf("got %dx%d, want 100x50", b.Dx(), b.Dy())
	}
}

func TestMakeReadsPNG(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, photo(400, 400))
	if _, err := Make(b.Bytes(), ".png", 320); err != nil {
		t.Fatal(err)
	}
}

// A phone photo is stored sideways with an EXIF "rotate me" flag. The
// thumbnail has to apply it, or the library shows sideways pictures.
func TestMakeAppliesExifOrientation(t *testing.T) {
	// 200x100, red left / blue right, flagged "rotate 90 clockwise" (6):
	// upright it is 100x200 with red on top, blue underneath.
	src := metatest.WithOrientation(t, encodeJPEG(t, photo(200, 100)), 6)
	out, err := Make(src, ".jpg", 320)
	if err != nil {
		t.Fatal(err)
	}
	img := decode(t, out)
	b := img.Bounds()
	if b.Dx() != 100 || b.Dy() != 200 {
		t.Fatalf("got %dx%d, want 100x200", b.Dx(), b.Dy())
	}
	if c := img.At(50, 20); !isRed(c) {
		t.Errorf("top should be red, got %v", c)
	}
	if c := img.At(50, 180); !isBlue(c) {
		t.Errorf("bottom should be blue, got %v", c)
	}
}

func TestMakeRejectsFormatsItCannotDecode(t *testing.T) {
	for _, ext := range []string{".heic", ".mp4", ".txt", ""} {
		if _, err := Make([]byte("whatever"), ext, 320); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%q: want ErrUnsupported, got %v", ext, err)
		}
	}
}

func TestMakeFailsCleanlyOnCorruptImage(t *testing.T) {
	if _, err := Make([]byte("not a jpeg"), ".jpg", 320); err == nil || errors.Is(err, ErrUnsupported) {
		t.Fatalf("want a decode error, got %v", err)
	}
}

func TestCacheRoundTrip(t *testing.T) {
	c, err := NewCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Get("abcdef", 320); ok {
		t.Fatal("empty cache should miss")
	}
	if err := c.Put("abcdef", 320, []byte("jpegbytes")); err != nil {
		t.Fatal(err)
	}
	got, ok := c.Get("abcdef", 320)
	if !ok || string(got) != "jpegbytes" {
		t.Fatalf("got %q %v", got, ok)
	}
	if _, ok := c.Get("abcdef", 1280); ok {
		t.Fatal("sizes are cached separately")
	}
}

func TestOnlyServedSizesAreValid(t *testing.T) {
	if !ValidSize(320) || !ValidSize(1280) || ValidSize(100) || ValidSize(99999) {
		t.Fatal("size allow-list is wrong")
	}
}
