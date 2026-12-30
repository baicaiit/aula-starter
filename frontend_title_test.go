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

type testSiteSettings struct {
	title string
}

func (testSiteSettings) Name() string { return "test-site-settings" }

func (module testSiteSettings) Register(_ context.Context, kit *aula.Kit) error {
	return aula.Handle(kit, aula.SettingsGet, func(context.Context, aula.SettingValuesInput) (map[string]string, error) {
		values := map[string]string{}
		if module.title != "" {
			values["site.title"] = module.title
		}
		return values, nil
	})
}

func TestFrontendTitleModulePrefersSavedSiteTitle(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config", "app.toml"), []byte("name = \"Starter App\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		name      string
		saved     string
		wantTitle string
	}{
		{name: "falls back to configured app name", saved: "", wantTitle: "Starter App"},
		{name: "prefers saved site title", saved: "Cards & Co", wantTitle: "Cards &amp; Co"},
		{name: "keeps literal dollar signs", saved: "Sale $100 & $$ <Store>", wantTitle: "Sale $100 &amp; $$ &lt;Store&gt;"},
	} {
		t.Run(item.name, func(t *testing.T) {
			app := newTestApp(t).Frontend(frontendConfig(root))
			app.Module(testSiteSettings{title: item.saved})
			app.Module(frontendTitleModule{})
			if err := app.Freeze(context.Background()); err != nil {
				t.Fatal(err)
			}
			response := httptest.NewRecorder()
			app.Kit().RouteRegistry().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/login", nil))
			if response.Code != http.StatusOK {
				t.Fatalf("GET /admin/login: status=%d", response.Code)
			}
			want := "<title>" + item.wantTitle + "</title>"
			if !strings.Contains(response.Body.String(), want) {
				t.Fatalf("shell title missing %q: %s", want, response.Body.String())
			}
		})
	}
}
