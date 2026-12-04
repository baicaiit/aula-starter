package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/duxweb/runa/queue"

	"github.com/duxweb/aula"
	"github.com/duxweb/aula-modules/data"
	"github.com/duxweb/aula-modules/system"
	"github.com/duxweb/aula-modules/system/contract"
	"github.com/duxweb/aula-starter/app/example"
	"github.com/duxweb/aula/setup"
)

func TestWorkOrderUsesSystemRoleScopes(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	t.Chdir(root)
	db, err := aula.OpenDatabase(ctx, root, setup.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(root, "work-orders.sqlite")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(ctx) })
	app := aula.New().Database(db).Use(system.Module{}, example.Module{}, data.Module{})
	if err := app.Freeze(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Runa().Shutdown(ctx) })
	const password = "Fixture-for-isolated-SQLite-only"
	if _, err := aula.Request(ctx, app.Kit(), contract.CreateAdmin, contract.CreateAdminInput{Username: "scope-fixture-root", Password: password, Name: "Root"}); err != nil {
		t.Fatal(err)
	}
	handler := app.Kit().RouteRegistry().Handler()
	call := func(method, path, token string, input any, want int) []byte {
		t.Helper()
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(method, "/api/admin"+path, bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != want {
			t.Fatalf("%s %s: status %d, want %d: %s", method, path, response.Code, want, response.Body)
		}
		return response.Body.Bytes()
	}
	login := func(username string) string {
		t.Helper()
		var result struct{ Data struct{ Token string } }
		if err := json.Unmarshal(call("POST", "/login", "", map[string]any{"username": username, "password": password}, 200), &result); err != nil || result.Data.Token == "" {
			t.Fatalf("login did not return a session: %v", err)
		}
		return result.Data.Token
	}
	id := func(data []byte) uint64 {
		t.Helper()
		var result struct{ ID uint64 }
		if err := json.Unmarshal(data, &result); err != nil || result.ID == 0 {
			t.Fatalf("invalid ID in %s: %v", data, err)
		}
		return result.ID
	}
	admin := login("scope-fixture-root")
	var options struct{ Data []struct{ Value string } }
	if err := json.Unmarshal(call("GET", "/system/roles/data-scope-options", admin, nil, 200), &options); err != nil {
		t.Fatal(err)
	}
	selected := make(map[string]bool)
	for _, option := range options.Data {
		selected[option.Value] = true
	}
	if !selected["example.work_order"] || !selected["system.file"] || selected["system.role"] {
		t.Fatalf("only opted-in resources should be discovered, got %v", selected)
	}
	deptA := id(call("POST", "/departments", admin, map[string]any{"name": "Scope A"}, 200))
	deptB := id(call("POST", "/departments", admin, map[string]any{"name": "Scope B"}, 200))
	permissions := []string{"example.work_order.list", "example.work_order.show", "example.work_order.create", "example.work_order.edit", "data.export.list", "data.export.create", "system.schedule.create", "system.schedule.run"}
	role := id(call("POST", "/roles", admin, map[string]any{
		"name": "Scope fixture editors", "permissions": permissions,
		"data_scopes": []map[string]string{{"resource": "example.work_order", "read": "all", "write": "department"}},
	}, 200))
	for _, user := range []struct {
		name       string
		department uint64
	}{{"scope-fixture-a", deptA}, {"scope-fixture-b", deptB}} {
		call("POST", "/administrators", admin, map[string]any{"username": user.name, "name": user.name, "password": password, "enabled": true, "role_id": role, "department_id": user.department}, 200)
	}
	a, b := login("scope-fixture-a"), login("scope-fixture-b")
	first := id(call("POST", "/work-orders", a, map[string]any{"title": "Department A", "description": "Created in A"}, 200))
	other := id(call("POST", "/work-orders", b, map[string]any{"title": "Department B", "description": "Created in B"}, 200))
	ownPath, otherPath := fmt.Sprintf("/work-orders/%d", first), fmt.Sprintf("/work-orders/%d", other)
	var list struct{ Meta struct{ Total int } }
	if err := json.Unmarshal(call("GET", "/work-orders?pageSize=1", a, nil, 200), &list); err != nil || list.Meta.Total != 2 {
		t.Fatalf("the role should read both departments, total=%d: %v", list.Meta.Total, err)
	}
	for path, want := range map[string]bool{ownPath: true, otherPath: false} {
		var detail struct{ Writable *bool }
		if err := json.Unmarshal(call("GET", path, a, nil, 200), &detail); err != nil || detail.Writable == nil || *detail.Writable != want {
			t.Fatalf("%s writable should be %v: %v", path, want, err)
		}
	}
	call("PUT", otherPath, a, map[string]any{"title": "Denied"}, 404)
	call("PUT", ownPath, a, map[string]any{"title": "A edited"}, 200)
	call("DELETE", ownPath, a, nil, 403)
	call("PUT", fmt.Sprintf("/roles/%d", role), admin, map[string]any{"data_scopes": []map[string]string{{"resource": "example.work_order", "read": "department", "write": "none"}}}, 200)
	call("GET", ownPath, a, nil, 200)
	call("GET", otherPath, a, nil, 404)
	call("PUT", ownPath, a, map[string]any{"title": "Denied after narrowing"}, 404)

	// The same role restriction applies to a published report and to its aggregate.
	definition := id(call("POST", "/data/reports/definitions", admin, map[string]any{
		"name": "Work orders by department", "slug": "department-orders", "dataset_key": "example.work_orders",
		"mode": "summary", "visibility": "all", "publish": map[string]any{"enabled": true, "menu_parent": "example"},
		"summary": map[string]any{"group_by": []string{"department_id"}, "metrics": []map[string]string{{"alias": "orders", "field": "*", "op": "count"}}},
	}, 200))
	for _, fixture := range []struct {
		token      string
		department uint64
	}{{a, deptA}, {b, deptB}} {
		var result struct {
			Data struct {
				Rows []struct {
					DepartmentID uint64 `json:"department_id"`
					Orders       int    `json:"orders"`
				}
				Total int
			}
		}
		if err := json.Unmarshal(call("POST", "/data/reports/query", fixture.token, map[string]any{"report_id": definition}, 200), &result); err != nil ||
			result.Data.Total != 1 || len(result.Data.Rows) != 1 || result.Data.Rows[0].DepartmentID != fixture.department || result.Data.Rows[0].Orders != 1 {
			t.Fatalf("report scope for department %d: %+v, %v", fixture.department, result, err)
		}
	}
	// A subscription always runs as its creator, including when someone else triggers it.
	var subscription struct {
		Data struct {
			ID    uint64
			Queue string
		}
	}
	resp := call("POST", "/system/schedules", a, map[string]any{
		"name": "Department A daily report", "task_key": "data.report.export", "cron_expr": "0 8 * * *", "timezone": "Asia/Shanghai", "enabled": false,
		"params": fmt.Sprintf(`{"report_id":%d,"format":"json","_schedule_admin":"1"}`, definition),
	}, 200)
	if err := json.Unmarshal(resp, &subscription); err != nil || subscription.Data.ID == 0 || subscription.Data.Queue != "data" {
		t.Fatalf("report subscription: %s, %v", resp, err)
	}
	var run struct{ Data struct{ Status string } }
	resp = call("POST", fmt.Sprintf("/system/schedules/%d/run", subscription.Data.ID), admin, nil, 200)
	if err := json.Unmarshal(resp, &run); err != nil || run.Data.Status != "queued" {
		t.Fatalf("queue subscription: %s, %v", resp, err)
	}
	worker := queue.NewUnit(app.Kit().Queues(), "data")
	if err := worker.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = worker.Stop(ctx) })
	var exports struct {
		Items []struct {
			ID     uint64
			Status string
			Error  string
		}
		Total int
	}
	for deadline := time.Now().Add(12 * time.Second); ; {
		if err := json.Unmarshal(call("GET", "/data/exports", a, nil, 200), &exports); err != nil {
			t.Fatal(err)
		}
		if exports.Total == 1 && len(exports.Items) == 1 && exports.Items[0].Status == "succeeded" {
			break
		}
		if time.Now().After(deadline) || len(exports.Items) > 0 && exports.Items[0].Status == "failed" {
			t.Fatalf("subscribed export: %+v", exports)
		}
		time.Sleep(25 * time.Millisecond)
	}
	path := fmt.Sprintf("/data/exports/%d/download", exports.Items[0].ID)
	var records []struct {
		DepartmentID uint64 `json:"department_id"`
		Orders       int
	}
	if err := json.Unmarshal(call("GET", path, a, nil, 200), &records); err != nil || len(records) != 1 || records[0].DepartmentID != deptA || records[0].Orders != 1 {
		t.Fatalf("downloaded subscription report: %+v, %v", records, err)
	}
	call("GET", path, b, nil, 404)

}
