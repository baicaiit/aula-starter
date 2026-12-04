package admin

import (
	"github.com/duxweb/aula"
	"github.com/duxweb/runa/route"
)

func Register(kit *aula.Kit) error {
	kit.Admin().Get("/example/status", func(ctx *route.Context) error {
		return ctx.JSON(map[string]any{"data": map[string]string{"status": "ready"}})
	}).Name("example.status").Summary("Example module status")
	return registerWorkOrders(kit)
}
