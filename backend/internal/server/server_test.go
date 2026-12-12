package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Vaishnavi9843/engineering-command-center/internal/github"
)

func TestServesFrontendAndAPI(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("INDEX"), 0o644)
	os.Mkdir(filepath.Join(dir, "assets"), 0o755)
	os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("JS"), 0o644)

	h := New(":0", github.New("http://unused", "o/r", ""), dir).Handler

	cases := []struct {
		path string
		code int
		body string
	}{
		{"/", 200, "INDEX"},
		{"/assets/app.js", 200, "JS"},
		{"/some/client/route", 200, "INDEX"}, // single-page-app fallback
		{"/api/health", 200, "healthy"},
		{"/api/nope", 404, ""},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.body) {
			t.Errorf("%s: got %d %q", c.path, rec.Code, rec.Body.String())
		}
	}
}
