package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/duxweb/aula"
)

func configuredSiteTitle(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "config", "app.toml"))
	if err != nil {
		return ""
	}
	var values struct {
		SiteTitle string `toml:"site_title"`
		Name      string `toml:"name"`
	}
	if err := toml.Unmarshal(data, &values); err != nil {
		return ""
	}
	if title := strings.TrimSpace(values.SiteTitle); title != "" {
		return title
	}
	return strings.TrimSpace(values.Name)
}

func frontendConfig(root string) aula.FrontendConfig {
	title := configuredSiteTitle(root)
	if title == "" {
		title = "Aula"
	}
	config := aula.FrontendConfig{
		ID:      "aula",
		Title:   title,
		Public:  os.DirFS(filepath.Join(root, "public")),
		BaseURL: os.Getenv("AULA_FRONTEND_URL"),
	}
	if dir := os.Getenv("AULA_FRONTEND_DIR"); dir != "" {
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(root, dir)
		}
		config.Base = os.DirFS(dir)
	}
	return config
}
