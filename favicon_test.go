package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/duxweb/aula"
)

func TestFaviconModuleServesRootIcons(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"public/favicon.ico": "ico-bytes",
		"public/favicon.svg": "<svg/>",
	}
	for name, content := range files {
		filename := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app := aula.New().Module(faviconModule{root: root})
	if err := app.Freeze(context.Background()); err != nil {
		t.Fatal(err)
	}
	handler := app.Kit().RouteRegistry().Handler()
	for name, want := range map[string]struct {
		body        string
		contentType string
	}{
		"/favicon.ico": {body: files["public/favicon.ico"], contentType: "image/x-icon"},
		"/favicon.svg": {body: files["public/favicon.svg"], contentType: "image/svg+xml"},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, name, nil))
		if response.Code != http.StatusOK || response.Body.String() != want.body {
			t.Fatalf("GET %s: status=%d body=%q", name, response.Code, response.Body.String())
		}
		if got := response.Header().Get("Content-Type"); got != want.contentType {
			t.Fatalf("GET %s: Content-Type=%q, want %q", name, got, want.contentType)
		}
		if got := response.Header().Get("Cache-Control"); got != "public, max-age=3600" {
			t.Fatalf("GET %s: Cache-Control=%q", name, got)
		}
	}
}

func TestFaviconModuleSkipsMissingFiles(t *testing.T) {
	app := aula.New().Module(faviconModule{root: t.TempDir()})
	if err := app.Freeze(context.Background()); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.Kit().RouteRegistry().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/favicon.ico", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("GET /favicon.ico without file: status=%d", response.Code)
	}
}
