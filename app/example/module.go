package example

import (
	"context"

	"github.com/duxweb/aula"
	"github.com/duxweb/aula-modules/system/contract"
	"github.com/duxweb/aula-starter/app/example/admin"
	"github.com/duxweb/aula-starter/app/example/internal/model"
	"github.com/duxweb/aula-starter/app/example/internal/service"
	"github.com/duxweb/aula/menu"
)

type Module struct{}

func (Module) Name() string { return "example" }

func (Module) Register(_ context.Context, kit *aula.Kit) error {
	if err := service.RegisterReportDatasets(kit); err != nil {
		return err
	}
	if err := kit.Models(model.WorkOrder{}); err != nil {
		return err
	}
	if err := kit.Permissions().Resource("example.status", "System status", "example.status"); err != nil {
		return err
	}
	if err := kit.Pages().Add(
		aula.PageRoute{Name: "example.status", Path: "/example/status", Page: "pages/status.json", Title: "System status", TitleKey: "example.status"},
		aula.PageRoute{
			Name: admin.WorkOrderResource + ".show", Path: "/example/work-orders/:id", Module: "pages/work-orders-show.js",
			Title: "Work order details", TitleKey: "example.page.work_orders.show.title",
		},
	); err != nil {
		return err
	}
	if err := kit.Menus().Add(menu.Dir("example", "Example").LabelKey("example.title").Icon("activity").Sort(1000).Children(
		menu.Preset("example.status"),
	)); err != nil {
		return err
	}
	if err := admin.Register(kit); err != nil {
		return err
	}
	if err := contract.RegisterFileParent(kit, admin.WorkOrderResource); err != nil {
		return err
	}
	return kit.Assets(assets)
}
