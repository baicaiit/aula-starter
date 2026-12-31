package main

import (
	_ "embed"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/duxweb/runa/route"
)

//go:embed public/favicon.ico
var defaultFaviconICO []byte

//go:embed public/favicon.svg
var defaultFaviconSVG []byte

// Register host routes directly because Aula only loads the installer before setup.
func registerFavicons(routes *route.Registry, root string) {
	public := os.DirFS(filepath.Join(root, "public"))
	registerFavicon(routes, public, "favicon.ico", "image/x-icon", defaultFaviconICO)
	registerFavicon(routes, public, "favicon.svg", "image/svg+xml", defaultFaviconSVG)
}

func registerFavicon(routes *route.Registry, public fs.FS, name, contentType string, data []byte) {
	if content, err := fs.ReadFile(public, name); err == nil {
		data = content
	}
	routes.Get("/"+name, func(ctx *route.Context) error {
		ctx.Response().Header().Set("Content-Type", contentType)
		ctx.Response().Header().Set("Cache-Control", "public, max-age=3600")
		return ctx.Send(data)
	}).Name("favicon." + name).SkipDoc().SkipAuth().SkipPermission()
}
