package webdashboard

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// TestStaticRoutes_ServeAssetsWithCorrectMIME guards the SPA blank-page bug:
// /assets/*.js and *.css must be served as real files with the correct
// Content-Type, not fall through to index.html (which broke module loading and
// left the page white). SPA routes still fall back to index.html.
func TestStaticRoutes_ServeAssetsWithCorrectMIME(t *testing.T) {
	// Discover a real hashed asset name so the test survives frontend rebuilds.
	entries, err := fs.ReadDir(distFS, "dist/assets")
	if err != nil {
		t.Skipf("no embedded dashboard assets (frontend not built): %v", err)
	}
	var jsFile, cssFile string
	for _, e := range entries {
		switch {
		case strings.HasSuffix(e.Name(), ".js"):
			jsFile = e.Name()
		case strings.HasSuffix(e.Name(), ".css"):
			cssFile = e.Name()
		}
	}
	if jsFile == "" {
		t.Skip("no .js asset embedded")
	}

	s := New(nil, utils.DefaultConfig(), 0)
	s.router = http.NewServeMux()
	s.registerStaticRoutes()

	cases := []struct {
		name       string
		path       string
		wantCTPart string
		mustBeReal bool // asset content, never the index.html shell
	}{
		{"js asset", "/assets/" + jsFile, "javascript", true},
		{"spa shell", "/", "text/html", false},
		{"spa route", "/sessions/42", "text/html", false},
	}
	if cssFile != "" {
		cases = append(cases, struct {
			name       string
			path       string
			wantCTPart string
			mustBeReal bool
		}{"css asset", "/assets/" + cssFile, "css", true})
	}

	for _, c := range cases {
		rec := httptest.NewRecorder()
		s.router.ServeHTTP(rec, httptest.NewRequest("GET", c.path, nil))

		if rec.Code != http.StatusOK {
			t.Errorf("%s (%s): status %d, want 200", c.name, c.path, rec.Code)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, c.wantCTPart) {
			t.Errorf("%s (%s): Content-Type %q, want contains %q", c.name, c.path, ct, c.wantCTPart)
		}
		if c.mustBeReal && strings.HasPrefix(strings.TrimSpace(rec.Body.String()), "<!doctype") {
			t.Errorf("%s (%s): served index.html instead of the real asset (blank-page bug)", c.name, c.path)
		}
	}
}
