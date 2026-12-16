package release

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, test := range []struct {
		candidate, current string
		want               bool
	}{
		{"v0.1.11", "v0.1.10", true},
		{"v0.2.0", "v0.1.999", true},
		{"v1.0.0", "v0.9.9", true},
		{"v0.1.10", "v0.1.10", false},
		{"v0.1.9", "v0.1.10", false},
		{"v0.1.10", "v0.1.10-rc.1", true},
		{"v0.1.10-rc.1", "v0.1.10", false},
		{"v0.1.11", "dev", false},
		{"latest", "v0.1.10", false},
	} {
		if got := Newer(test.candidate, test.current); got != test.want {
			t.Errorf("Newer(%q, %q) = %v", test.candidate, test.current, got)
		}
	}
}

func TestLatestReadsTheRedirect(t *testing.T) {
	for _, test := range []struct {
		name, location, want string
	}{
		{"published", "/quiro90/liteSpec/releases/tag/v0.1.11", "v0.1.11"},
		{"without releases", "/quiro90/liteSpec/releases", ""},
		{"unexpected tag", "/quiro90/liteSpec/releases/tag/v0.1.11-%1b[31m", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/releases/latest" {
					t.Errorf("unexpected request to %s", r.URL.Path)
				}
				w.Header().Set("Location", test.location)
				w.WriteHeader(http.StatusFound)
			}))
			defer server.Close()
			got, err := latest(t.Context(), server.URL+"/releases")
			if got != test.want || (err == nil) != (test.want != "") {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}
