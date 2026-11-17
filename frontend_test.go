package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duxweb/aula"
)

func TestFrontendUsesProjectBuildAndPublicDirectory(t *testing.T) {
	root := t.TempDir()
	buildDir := filepath.Join(root, "web", "dist")
	files := map[string]string{
		"web/dist/lumi-admin.js":                         `import("./chunks/custom.js")`,
		"web/dist/lumi-admin.css":                        "body { color: blue }",
		"web/dist/chunks/custom.js":                      "export const project = true",
		"public/admin/brand.svg":                         `<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"public/admin/assets/example/pages/welcome.json": `{"root":"custom","elements":{}}`,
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
	for _, dir := range []string{"web/dist", buildDir} {
		t.Run(dir, func(t *testing.T) {
			t.Setenv("AULA_FRONTEND_DIR", dir)
			t.Setenv("AULA_FRONTEND_URL", "/project-ui/")
			app := aula.New().Frontend(frontendConfig(root))
			if err := app.Freeze(context.Background()); err != nil {
				t.Fatal(err)
			}
			handler := app.Kit().RouteRegistry().Handler()
			for name, content := range files {
				url := "/project-ui/" + strings.TrimPrefix(name, "web/dist/")
				if strings.HasPrefix(name, "public/") {
					url = "/" + strings.TrimPrefix(name, "public/")
				}
				response := httptest.NewRecorder()
				handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, url, nil))
				if response.Code != http.StatusOK || response.Body.String() != content {
					t.Fatalf("project asset %s: status=%d body=%s", url, response.Code, response.Body.String())
				}
			}
		})
	}
}

func TestFrontendDefaultsToEmbeddedBuild(t *testing.T) {
	t.Setenv("AULA_FRONTEND_DIR", "")
	t.Setenv("AULA_FRONTEND_URL", "")
	app := aula.New().Frontend(frontendConfig(t.TempDir()))
	if err := app.Freeze(context.Background()); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.Kit().RouteRegistry().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/lumi/lumi-admin.js", nil))
	if response.Code != http.StatusOK || response.Body.Len() < 1_000_000 {
		t.Fatalf("default build: status=%d bytes=%d", response.Code, response.Body.Len())
	}
}
