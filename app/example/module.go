package example

import (
	"context"

	"github.com/duxweb/aula"
	"github.com/duxweb/aula/menu"
	"github.com/duxweb/runa/route"
)

type Module struct{}

func (Module) Name() string { return "example" }

func (Module) Register(_ context.Context, kit *aula.Kit) error {
	kit.Admin().Get("/example/status", func(ctx *route.Context) error {
		return ctx.JSON(map[string]any{"data": map[string]string{"status": "ready"}})
	}).Name("example.status").Summary("Example module status")
	if err := kit.Menus().Add(menu.Dir("example", "Example").Icon("activity").Sort(1000).Children(
		menu.Page("example.status", "System status").LabelKey("example.status").Path("/example/status").Page("pages/status.json"),
	)); err != nil {
		return err
	}
	return kit.Assets(assets)
}
