package main

import (
	"os"
	"path/filepath"

	"github.com/duxweb/aula"
)

func frontendConfig(root string) aula.FrontendConfig {
	config := aula.FrontendConfig{
		ID:      "aula",
		Title:   "Aula Admin",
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
