package admin

import (
	"strings"

	"github.com/duxweb/aula"
	"github.com/duxweb/aula-starter/app/example/internal/model"
	"github.com/duxweb/oro"
	"github.com/duxweb/runa/crud"
	"github.com/duxweb/runa/validate"
)

const WorkOrderResource = "example.work_order"

type workOrderView struct {
	*model.WorkOrder
	Writable bool `json:"writable"`
}

func registerWorkOrders(kit *aula.Kit) error {
	return aula.Resource[model.WorkOrder](kit, WorkOrderResource, "/work-orders").
		Label("Department work orders", WorkOrderResource).
		Parent("example").Icon("task-01").Sort(10).
		FrontendPath("/example/work-orders").Page("pages/work-orders.json").
		Search("Title", "Description").
		DataScope(aula.DataScopeFields{Owner: "OwnerID", Department: "DepartmentID"}).
		CRUD(func(builder *crud.Builder[model.WorkOrder, *oro.ModelQuery[model.WorkOrder]]) {
			builder.Actions(crud.ListAction, crud.ShowAction, crud.CreateAction, crud.EditAction, crud.DeleteAction).
				Format(func(ctx *crud.Context[model.WorkOrder], fields *crud.Formatter[model.WorkOrder]) {
					fields.Field("title").To(&ctx.Model.Title)
					fields.Field("description").To(&ctx.Model.Description)
					fields.Field("priority").To(&ctx.Model.Priority)
					fields.Field("status").To(&ctx.Model.Status)
				}, crud.CreateAction, crud.EditAction).
				Before(func(ctx *crud.Context[model.WorkOrder]) error {
					translate := kit.Translator(ctx.Context)
					validator := validate.New(ctx.Model, ctx)
					validator.Field("title").Value(strings.TrimSpace(ctx.Model.Title)).
						Required(translate("example.error.work_order_title_required", "Enter a title"))
					validator.Field("title").Value(ctx.Model.Title).
						MaxLen(model.WorkOrderTitleLimit, translate("example.error.work_order_title_length", "Enter a title of at most 160 characters"))
					if ctx.Model.Priority == "" {
						ctx.Model.Priority = "normal"
					}
					if ctx.Model.Status == "" {
						ctx.Model.Status = "open"
					}
					validator.Field("priority").Value(ctx.Model.Priority).Regex("^(low|normal|high)$", translate("example.error.work_order_priority", "Choose a work order priority"))
					validator.Field("status").Value(ctx.Model.Status).Regex("^(open|in_progress|closed)$", translate("example.error.work_order_status", "Choose a work order status"))
					return validator.Run()
				}, crud.CreateAction, crud.EditAction).
				Transform(func(ctx *crud.Context[model.WorkOrder], row *model.WorkOrder) workOrderView {
					grant := aula.CurrentDataScope(ctx)
					return workOrderView{WorkOrder: row, Writable: grant.Allows(row.OwnerID, row.DepartmentID, true)}
				})
		}).Register()
}
