package meta

import (
	"testing"
	"time"

	"github.com/Koded0214h/relic/backend/internal/meta/metatest"
)

func TestExtractReadsCaptureDetails(t *testing.T) {
	m := Extract(metatest.JPEGWithExif(t))
	if !m.Valid {
		t.Fatal("metadata not marked valid")
	}
	if want := time.Date(2026, 3, 14, 9, 26, 53, 0, time.UTC); !m.TakenAt.Equal(want) {
		t.Errorf("TakenAt = %v, want %v", m.TakenAt, want)
	}
	if m.CameraMake != "NIKON CORPORATION" || m.CameraModel != "NIKON D850" {
		t.Errorf("camera = %q %q", m.CameraMake, m.CameraModel)
	}
	if m.ISO != 400 {
		t.Errorf("ISO = %d, want 400", m.ISO)
	}
}

func TestExtractIgnoresNonImages(t *testing.T) {
	if m := Extract([]byte("not an image")); m.Valid {
		t.Fatal("plain text should have no metadata")
	}
}
