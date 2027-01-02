package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/duxweb/aula"
	"github.com/duxweb/runa"
)

func newTestApp(t *testing.T) *aula.App {
	t.Helper()
	app := aula.New(runa.DataPath(t.TempDir()))
	t.Cleanup(func() {
		if err := app.Runa().Shutdown(context.Background()); err != nil {
			t.Errorf("shut down test app: %v", err)
		}
	})
	return app
}

func TestFrontendTitleDefaultsToConfiguredSiteTitle(t *testing.T) {
	t.Setenv("AULA_FRONTEND_DIR", "")
	t.Setenv("AULA_FRONTEND_URL", "")
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config", "app.toml"), []byte("name = \"Starter App\"\nsite_title = \"Starter Site\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if title := frontendConfig(root).Title; title != "Starter Site" {
		t.Fatalf("configured site_title = %q, want %q", title, "Starter Site")
	}
	if err := os.WriteFile(filepath.Join(root, "config", "app.toml"), []byte("name = \"Starter App\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if title := frontendConfig(root).Title; title != "Starter App" {
		t.Fatalf("name fallback title = %q, want %q", title, "Starter App")
	}
	if title := frontendConfig(t.TempDir()).Title; title != "Aula" {
		t.Fatalf("missing config title = %q, want %q", title, "Aula")
	}
}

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
			app := newTestApp(t).Frontend(frontendConfig(root))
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

func TestDefaultSignInBrandMatchesSiteSettings(t *testing.T) {
	t.Setenv("AULA_FRONTEND_DIR", "")
	t.Setenv("AULA_FRONTEND_URL", "")
	app := newTestApp(t).Frontend(frontendConfig(t.TempDir()))
	if err := app.Freeze(t.Context()); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.Kit().RouteRegistry().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/config.json", nil))
	var config struct {
		Panels struct{ Login struct{ Title string } }
	}
	if err := json.Unmarshal(response.Body.Bytes(), &config); err != nil || config.Panels.Login.Title != "Aula" {
		t.Fatalf("default sign-in title = %q, err = %v", config.Panels.Login.Title, err)
	}
}

func TestFrontendDefaultsToEmbeddedBuild(t *testing.T) {
	t.Setenv("AULA_FRONTEND_DIR", "")
	t.Setenv("AULA_FRONTEND_URL", "")
	app := newTestApp(t).Frontend(frontendConfig(t.TempDir()))
	if err := app.Freeze(context.Background()); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.Kit().RouteRegistry().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/lumi/lumi-admin.js", nil))
	if response.Code != http.StatusOK || response.Body.Len() < 1_000_000 {
		t.Fatalf("default build: status=%d bytes=%d", response.Code, response.Body.Len())
	}
}

func TestFrontendAutoDiscoversHostExtensions(t *testing.T) {
	t.Setenv("AULA_FRONTEND_DIR", "")
	t.Setenv("AULA_FRONTEND_URL", "")
	root := t.TempDir()
	extJS := `export default () => ({ components: {} });`
	extCSS := `.starter-ext { color: teal; }`
	for name, content := range map[string]string{
		"public/admin/ext/index.js":  extJS,
		"public/admin/ext/index.css": extCSS,
	} {
		filename := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	app := newTestApp(t).Frontend(frontendConfig(root))
	if err := app.Freeze(context.Background()); err != nil {
		t.Fatal(err)
	}
	handler := app.Kit().RouteRegistry().Handler()

	cfgRes := httptest.NewRecorder()
	handler.ServeHTTP(cfgRes, httptest.NewRequest(http.MethodGet, "/admin/config.json", nil))
	if cfgRes.Code != http.StatusOK {
		t.Fatalf("config.json status=%d body=%s", cfgRes.Code, cfgRes.Body.String())
	}
	var cfg struct {
		Modules []string `json:"modules"`
	}
	if err := json.Unmarshal(cfgRes.Body.Bytes(), &cfg); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(cfg.Modules, "/admin/ext/index.js") {
		t.Fatalf("expected /admin/ext/index.js in config.modules, got %#v", cfg.Modules)
	}

	jsRes := httptest.NewRecorder()
	handler.ServeHTTP(jsRes, httptest.NewRequest(http.MethodGet, "/admin/ext/index.js", nil))
	if jsRes.Code != http.StatusOK || jsRes.Body.String() != extJS {
		t.Fatalf("GET /admin/ext/index.js: status=%d body=%q", jsRes.Code, jsRes.Body.String())
	}

	htmlRes := httptest.NewRecorder()
	handler.ServeHTTP(htmlRes, httptest.NewRequest(http.MethodGet, "/admin/dashboard", nil))
	if htmlRes.Code != http.StatusOK || !strings.Contains(htmlRes.Body.String(), `<link rel="stylesheet" href="/admin/ext/index.css">`) {
		t.Fatalf("expected /admin/ext/index.css link in HTML, status=%d body=%s", htmlRes.Code, htmlRes.Body.String())
	}
}
