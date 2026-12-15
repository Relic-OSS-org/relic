package archive

import (
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
)

// The verify route once had a typo ("/shoots{shootID}/verify") and never
// matched. Assert every route the API promises is actually registered.
func TestMountRegistersRoutes(t *testing.T) {
	r := chi.NewRouter()
	Mount(r)

	want := map[string]bool{
		http.MethodPost + " /shoots/{shootID}/archive": false,
		http.MethodPost + " /shoots/{shootID}/verify":  false,
		http.MethodGet + " /jobs/{jobID}":              false,
		http.MethodGet + " /jobs/{jobID}/events":       false,
	}

	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		key := method + " " + route
		if _, ok := want[key]; ok {
			want[key] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for key, found := range want {
		if !found {
			t.Errorf("route not registered: %s", key)
		}
	}
}
