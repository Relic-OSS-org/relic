// Package metatest builds small JPEGs with known EXIF for tests.
package metatest

import (
	"bytes"
	"testing"

	"github.com/dsoprea/go-exif/v3"
	exifcommon "github.com/dsoprea/go-exif/v3/common"
)

// JPEGWithExif builds a minimal JPEG whose APP1 segment carries the given tags.
func JPEGWithExif(t *testing.T) []byte {
	t.Helper()
	im, err := exifcommon.NewIfdMappingWithStandard()
	if err != nil {
		t.Fatal(err)
	}
	ti := exif.NewTagIndex()
	ib := exif.NewIfdBuilder(im, ti, exifcommon.IfdStandardIfdIdentity, exifcommon.EncodeDefaultByteOrder)
	if err := ib.AddStandardWithName("Make", "NIKON CORPORATION"); err != nil {
		t.Fatal(err)
	}
	if err := ib.AddStandardWithName("Model", "NIKON D850"); err != nil {
		t.Fatal(err)
	}
	exifIb, err := exif.GetOrCreateIbFromRootIb(ib, "IFD/Exif")
	if err != nil {
		t.Fatal(err)
	}
	if err := exifIb.AddStandardWithName("DateTimeOriginal", "2026:03:14 09:26:53"); err != nil {
		t.Fatal(err)
	}
	if err := exifIb.AddStandardWithName("ISOSpeedRatings", []uint16{400}); err != nil {
		t.Fatal(err)
	}
	data, err := exif.NewIfdByteEncoder().EncodeToExif(ib)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	b.Write([]byte{0xFF, 0xD8, 0xFF, 0xE1})
	n := len(data) + 2 + 6
	b.Write([]byte{byte(n >> 8), byte(n)})
	b.WriteString("Exif\x00\x00")
	b.Write(data)
	b.Write([]byte{0xFF, 0xD9})
	return b.Bytes()
}

// WithOrientation inserts an EXIF APP1 segment carrying the given orientation
// (1-8) right after the SOI of an existing JPEG.
func WithOrientation(t *testing.T, jpegBytes []byte, orientation uint16) []byte {
	t.Helper()
	im, err := exifcommon.NewIfdMappingWithStandard()
	if err != nil {
		t.Fatal(err)
	}
	ib := exif.NewIfdBuilder(im, exif.NewTagIndex(), exifcommon.IfdStandardIfdIdentity, exifcommon.EncodeDefaultByteOrder)
	if err := ib.AddStandardWithName("Orientation", []uint16{orientation}); err != nil {
		t.Fatal(err)
	}
	data, err := exif.NewIfdByteEncoder().EncodeToExif(ib)
	if err != nil {
		t.Fatal(err)
	}
	n := len(data) + 2 + 6
	var b bytes.Buffer
	b.Write(jpegBytes[:2]) // SOI
	b.Write([]byte{0xFF, 0xE1, byte(n >> 8), byte(n)})
	b.WriteString("Exif\x00\x00")
	b.Write(data)
	b.Write(jpegBytes[2:])
	return b.Bytes()
}
