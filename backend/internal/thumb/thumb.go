// Package thumb makes small JPEG previews of photos and caches them on disk.
//
// Previews are derived data: the archived original is always the source of
// truth, so a missing or stale thumbnail is just regenerated.
package thumb

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // register decoders for image.Decode
	"os"
	"path/filepath"
	"strings"

	"github.com/dsoprea/go-exif/v3"
	"golang.org/x/image/draw"

	"github.com/Koded0214h/relic/backend/internal/codec/raw"
)

// Sizes are the longest edge in pixels. Only these are served, so the cache
// cannot be filled with arbitrary sizes by a client.
var Sizes = []int{320, 1280}

// DefaultSize is what the library grid uses and what is made at ingest.
const DefaultSize = 320

// ErrUnsupported means no preview can be made from this format (for example
// HEIC, which needs a decoder Relic does not ship). Callers show a placeholder.
var ErrUnsupported = errors.New("thumb: unsupported format")

// ValidSize reports whether n is one of the served sizes.
func ValidSize(n int) bool {
	for _, s := range Sizes {
		if s == n {
			return true
		}
	}
	return false
}

var rawExts = map[string]bool{".cr2": true, ".cr3": true, ".nef": true, ".arw": true, ".dng": true, ".raf": true, ".orf": true, ".rw2": true}

// Supported reports whether Make can try a file with this extension.
func Supported(ext string) bool {
	e := strings.ToLower(ext)
	return e == ".jpg" || e == ".jpeg" || e == ".png" || rawExts[e]
}

// Make decodes an image and returns a JPEG whose longest edge is at most
// size, upright according to its EXIF orientation. ext (".jpg", ".nef" ...)
// picks how to find the pixels: RAW files use the camera's embedded preview.
func Make(data []byte, ext string, size int) ([]byte, error) {
	src := data
	switch {
	case !Supported(ext):
		return nil, ErrUnsupported
	case rawExts[strings.ToLower(ext)]:
		p, ok := raw.Preview(data)
		if !ok {
			return nil, ErrUnsupported
		}
		src = p
	}

	img, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, fmt.Errorf("thumb: decode: %w", err)
	}
	img = orient(img, orientation(src))

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w > size || h > size {
		if w >= h {
			h, w = h*size/w, size
		} else {
			w, h = w*size/h, size
		}
		w, h = max(w, 1), max(h, 1)
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
		img = dst
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 82}); err != nil {
		return nil, fmt.Errorf("thumb: encode: %w", err)
	}
	return out.Bytes(), nil
}

// orientation reads the EXIF orientation tag (1 when absent or unreadable).
func orientation(data []byte) int {
	raw, err := exif.SearchAndExtractExif(data)
	if err != nil {
		return 1
	}
	entries, _, err := exif.GetFlatExifData(raw, nil)
	if err != nil {
		return 1
	}
	for _, e := range entries {
		if e.TagName == "Orientation" {
			if v, ok := e.Value.([]uint16); ok && len(v) > 0 {
				return int(v[0])
			}
		}
	}
	return 1
}

// orient returns img turned upright for EXIF orientation o (1-8).
func orient(img image.Image, o int) image.Image {
	if o < 2 || o > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	swap := o >= 5
	nw, nh := w, h
	if swap {
		nw, nh = h, w
	}
	out := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch o {
			case 2: // mirrored horizontally
				dx, dy = w-1-x, y
			case 3: // rotated 180
				dx, dy = w-1-x, h-1-y
			case 4: // mirrored vertically
				dx, dy = x, h-1-y
			case 5: // transposed
				dx, dy = y, x
			case 6: // rotate 90 clockwise
				dx, dy = h-1-y, x
			case 7: // transverse
				dx, dy = h-1-y, w-1-x
			case 8: // rotate 90 counter-clockwise
				dx, dy = y, w-1-x
			}
			out.Set(dx, dy, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

// Cache stores previews on disk, keyed by the hash of the archived object so
// duplicate files share one preview.
type Cache struct{ root string }

func NewCache(root string) (*Cache, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Cache{root: root}, nil
}

func (c *Cache) path(hash string, size int) string {
	if len(hash) < 2 {
		hash = "00" + hash
	}
	return filepath.Join(c.root, hash[:2], fmt.Sprintf("%s-%d.jpg", hash, size))
}

// Get returns a cached preview, or ok=false.
func (c *Cache) Get(hash string, size int) ([]byte, bool) {
	b, err := os.ReadFile(c.path(hash, size))
	return b, err == nil
}

// Put writes a preview atomically.
func (c *Cache) Put(hash string, size int, data []byte) error {
	dst := c.path(hash, size)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), "tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}
