package example

import "embed"

//go:embed all:pages all:locales
var assets embed.FS
