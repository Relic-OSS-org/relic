package config

import "testing"

// The Vite dev server listens on 5173. The default once said 5137, so a
// fresh checkout failed every credentialed request with a CORS error.
func TestDefaultCORSOriginMatchesViteDevServer(t *testing.T) {
	t.Setenv("RELIC_CORS_ORIGIN", "")
	t.Setenv("RELIC_DATA_DIR", t.TempDir())

	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.CORSOrigin != "http://localhost:5173" {
		t.Fatalf("default CORS origin = %q, want http://localhost:5173", c.CORSOrigin)
	}
}

func TestCORSOriginOverride(t *testing.T) {
	t.Setenv("RELIC_CORS_ORIGIN", "https://relic.example")
	t.Setenv("RELIC_DATA_DIR", t.TempDir())

	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.CORSOrigin != "https://relic.example" {
		t.Fatalf("override ignored: %q", c.CORSOrigin)
	}
}
