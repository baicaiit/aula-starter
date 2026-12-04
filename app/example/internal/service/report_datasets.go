package service

import (
	"github.com/duxweb/aula"
	"github.com/duxweb/aula-starter/app/example/internal/model"
)

func RegisterReportDatasets(kit *aula.Kit) error {
	fields := []aula.ReportField{
		aula.ReportDimension("id", "ID", "ID", "number"),
		aula.ReportDimension("title", "Title", "Title", "string"),
		aula.ReportDimension("department_id", "DepartmentID", "Department ID", "number"),
		aula.ReportDimension("priority", "Priority", "Priority", "enum"),
		aula.ReportDimension("status", "Status", "Status", "enum"),
		aula.ReportDimension("created_at", "CreatedAt", "Created at", "datetime"),
	}
	fields[0].DrillLink = "/example/work-orders/{id}"
	fields[3].Options = []aula.ReportOption{
		{Value: "low", Label: "Low", LabelKey: "example.dataset.work_orders.priority.low", Tone: "neutral"},
		{Value: "normal", Label: "Normal", LabelKey: "example.dataset.work_orders.priority.normal", Tone: "info"},
		{Value: "high", Label: "High", LabelKey: "example.dataset.work_orders.priority.high", Tone: "warning"},
	}
	fields[4].Options = []aula.ReportOption{
		{Value: "open", Label: "Open", LabelKey: "example.dataset.work_orders.status.open", Tone: "info"},
		{Value: "in_progress", Label: "In progress", LabelKey: "example.dataset.work_orders.status.in_progress", Tone: "brand"},
		{Value: "closed", Label: "Closed", LabelKey: "example.dataset.work_orders.status.closed", Tone: "success"},
	}
	for i := range fields {
		fields[i].LabelKey = "example.dataset.work_orders." + fields[i].Name
	}
	return kit.AddModelReportDataset[model.WorkOrder](aula.ReportDataset{
		Key:               "example.work_orders",
		Label:             "Work orders",
		LabelKey:          "example.dataset.work_orders",
		Group:             "example",
		Permission:        "example.work_order.list",
		DefaultSort:       "-created_at",
		Fields:            fields,
		DataScopeResource: "example.work_order",
	})
}
