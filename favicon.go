package main

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/duxweb/aula"
	"github.com/duxweb/runa/route"
)

// faviconModule serves the site favicon at the site root where browsers
// request it by default. Files live under public/favicon.ico and
// public/favicon.svg, with the older public/admin/ paths as a fallback.
type faviconModule struct {
	root string
}

func (faviconModule) Name() string { return "favicon" }

func (module faviconModule) Register(_ context.Context, kit *aula.Kit) error {
	public := os.DirFS(filepath.Join(module.root, "public"))
	registerFavicon(kit, public, "favicon.ico", "image/x-icon", "favicon.ico", "admin/favicon.ico")
	registerFavicon(kit, public, "favicon.svg", "image/svg+xml", "favicon.svg", "admin/favicon.svg")
	return nil
}

func registerFavicon(kit *aula.Kit, public fs.FS, name, contentType string, assetPaths ...string) {
	var data []byte
	for _, assetPath := range assetPaths {
		content, err := fs.ReadFile(public, assetPath)
		if err == nil {
			data = content
			break
		}
	}
	if data == nil {
		return
	}
	kit.Web().Get("/"+name, func(ctx *route.Context) error {
		ctx.Response().Header().Set("Content-Type", contentType)
		ctx.Response().Header().Set("Cache-Control", "public, max-age=3600")
		return ctx.Send(data)
	}).Name("favicon." + name).SkipAuth().SkipPermission()
}
