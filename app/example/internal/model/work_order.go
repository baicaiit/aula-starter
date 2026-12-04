package model

import "github.com/duxweb/oro"

const WorkOrderTitleLimit = 160

type WorkOrder struct {
	oro.Model
	Title        string `json:"title"`
	Priority     string `json:"priority"`
	Status       string `json:"status"`
	Description  string `json:"description"`
	OwnerID      uint64 `json:"owner_id"`
	DepartmentID uint64 `json:"department_id"`
}

func (WorkOrder) Define(schema *oro.SchemaBuilder) {
	schema.Table("example_work_orders")
	schema.Field("Title").String().Size(WorkOrderTitleLimit)
	schema.Field("Priority").String().Size(16).Default("normal")
	schema.Field("Status").String().Size(16).Default("open")
	schema.Field("Description").Text()
	schema.Field("OwnerID").UnsignedBigInt().Index()
	schema.Field("DepartmentID").UnsignedBigInt().Index()
}
