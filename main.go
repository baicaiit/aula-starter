package main

import (
	"context"
	"log"
	"os"

	"github.com/duxweb/aula"
	"github.com/duxweb/aula-starter/app/example"
)

func main() {
	addr := os.Getenv("AULA_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	root := os.Getenv("AULA_ROOT")
	plugins, err := pluginConfig(root)
	if err != nil {
		log.Fatal(err)
	}
	app := aula.New().
		Setup(aula.SetupConfig{Root: root}).
		Plugins(plugins).
		HTTPServer(addr).
		OpenAPI().
		Frontend(frontendConfig(root)).
		Use(projectModules()...).
		Use(example.Module{})
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
