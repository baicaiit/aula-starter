package main

import (
	"context"
	"log"
	"os"

	"github.com/duxweb/aula"
	"github.com/duxweb/aula-starter/app/example"
	"github.com/duxweb/runa"
	"github.com/duxweb/runa/auth"
	"github.com/duxweb/runa/cache"
	"github.com/duxweb/runa/event"
	"github.com/duxweb/runa/lock"
	runalog "github.com/duxweb/runa/log"
	"github.com/duxweb/runa/openapi"
	"github.com/duxweb/runa/queue"
	"github.com/duxweb/runa/route"
	"github.com/duxweb/runa/storage"
	"github.com/duxweb/runa/task"
)

func main() {
	addr := os.Getenv("AULA_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	root := os.Getenv("AULA_ROOT")
	if root == "" {
		root = "."
	}
	plugins, err := pluginConfig(root)
	if err != nil {
		log.Fatal(err)
	}

	app := runa.New(
		runa.BasePath(root),
		runa.ConfigPath("config"),
		runa.DataPath("storage"),
		runa.Timezone("Asia/Shanghai"),
	)
	app.Install(
		runalog.Provider(runalog.Register(runalog.DefaultName, runalog.Console())),
		auth.Provider(),
		event.Provider(),
		cache.Provider(),
		lock.Provider(),
		storage.Provider(),
		task.Provider(),
		queue.Provider(),
		route.Provider(route.Addr(addr)),
		openapi.Provider(aula.OpenAPIConfig()),
		aula.Provider(
			aula.WithSetup(aula.SetupConfig{Root: root}),
			aula.WithPlugins(plugins),
			aula.WithFrontend(frontendConfig(root)),
			aula.WithModules(append(projectModules(), example.Module{})...),
		),
	)
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
