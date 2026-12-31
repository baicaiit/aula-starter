package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/duxweb/aula"
)

func TestFaviconsBeforeSetup(t *testing.T) {
	for _, test := range []struct {
		name  string
		files map[string]string
		ico   []byte
		svg   []byte
	}{
		{
			name: "standalone binary",
			ico:  defaultFaviconICO,
			svg:  defaultFaviconSVG,
		},
		{
			name: "public overrides take precedence",
			files: map[string]string{
				"public/favicon.ico": "ico-bytes",
				"public/favicon.svg": "<svg/>",
			},
			ico: []byte("ico-bytes"),
			svg: []byte("<svg/>"),
		},
		{
			name: "ignore nested icons and fall back per format",
			files: map[string]string{
				"public/admin/favicon.ico": "ignored",
				"public/favicon.svg":       "<svg/>",
			},
			ico: defaultFaviconICO,
			svg: []byte("<svg/>"),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			t.Chdir(root)
			for name, content := range test.files {
				filename := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filename, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			app := newTestApp(t).Setup(aula.SetupConfig{Root: root})
			registerFavicons(app.Kit().RouteRegistry(), root)
			if err := app.Freeze(t.Context()); err != nil {
				t.Fatal(err)
			}
			handler := app.Kit().RouteRegistry().Handler()
			checkFavicon(t, handler, "/favicon.ico", "image/x-icon", test.ico)
			checkFavicon(t, handler, "/favicon.svg", "image/svg+xml", test.svg)
		})
	}
}

func checkFavicon(t *testing.T, handler http.Handler, path, contentType string, want []byte) {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != http.StatusOK || len(want) == 0 || !bytes.Equal(response.Body.Bytes(), want) {
		t.Fatalf("GET %s: status=%d bytes=%d, want %d bytes", path, response.Code, response.Body.Len(), len(want))
	}
	if got := response.Header().Get("Content-Type"); got != contentType {
		t.Fatalf("GET %s: Content-Type=%q, want %q", path, got, contentType)
	}
	if got := response.Header().Get("Cache-Control"); got != "public, max-age=3600" {
		t.Fatalf("GET %s: Cache-Control=%q", path, got)
	}
}
