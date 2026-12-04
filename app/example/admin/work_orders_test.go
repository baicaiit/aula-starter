package admin_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duxweb/aula"
	"github.com/duxweb/aula-modules/system/contract"
	"github.com/duxweb/aula-starter/app/example"
	"github.com/duxweb/aula-starter/app/example/internal/model"
	"github.com/duxweb/aula/aulatest"
	"github.com/duxweb/aula/setup"
	"github.com/duxweb/runa/auth"
)

const ordersAPI = "/api/admin/work-orders"

type workOrderResponse struct {
	model.WorkOrder
	Writable *bool `json:"writable"`
}

func TestExampleModuleContracts(t *testing.T) {
	app := newExampleApp(t)
	kit := app.Kit()
	assets, err := kit.AssetRegistry().FS("example")
	if err != nil {
		t.Fatal(err)
	}
	aulatest.CheckModule(t, "..", assets, []string{"en-US", "zh-CN"}, aulatest.Options{
		Module: "example", Kit: kit,
		NamedDrawers: map[string]string{"example.work_order.show": "ext/work-order-details.js"},
	})
	enabled, err := contract.FileParentEnabled(context.Background(), kit, "example.work_order")
	if err != nil || !enabled {
		t.Fatalf("work order attachment registration = %v, error = %v", enabled, err)
	}
	for name, path := range map[string]string{
		"example.status":          "/example/status",
		"example.work_order.list": "/example/work-orders",
	} {
		page, ok := kit.PageRegistry().Get(name)
		if !ok || page.Path != path {
			t.Fatalf("page %s = %#v, want path %s", name, page, path)
		}
		trail := kit.MenuRegistry().Trail(name)
		if len(trail) != 2 || trail[0].Alias != "example" {
			t.Fatalf("preset %s is not under the example directory: %#v", name, trail)
		}
	}
	detail, ok := kit.PageRegistry().Get("example.work_order.show")
	if !ok || detail.Path != "/example/work-orders/:id" || detail.Module != "pages/work-orders-show.js" {
		t.Fatalf("work order detail page = %#v", detail)
	}
	if _, err := fs.Stat(assets, detail.Module); err != nil {
		t.Fatal(err)
	}
	var status struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	body := exampleRequest(t, app, aula.DataScopeGrant{}, http.MethodGet, "/api/admin/example/status", "", http.StatusOK)
	if err := json.Unmarshal(body, &status); err != nil || status.Data.Status != "ready" {
		t.Fatalf("status = %s, error = %v", body, err)
	}
}

func TestWorkOrderScopedCRUD(t *testing.T) {
	app := newExampleApp(t)
	mine := aula.DataScopeGrant{ActorID: 51, DepartmentID: 7, Read: aula.ScopeDepartment, Write: aula.ScopeSelf}
	other := aula.DataScopeGrant{ActorID: 52, DepartmentID: 8, Read: aula.ScopeDepartment, Write: aula.ScopeSelf}
	peer := aula.DataScopeGrant{ActorID: 53, DepartmentID: mine.DepartmentID, Read: aula.ScopeDepartment, Write: aula.ScopeSelf}
	exampleRequest(t, app, mine, http.MethodPost, ordersAPI, `{"title":"  "}`, http.StatusBadRequest)
	body := exampleRequest(t, app, mine, http.MethodPost, ordersAPI,
		`{"id":999,"title":"Pump request","description":"Replace valve","owner_id":52,"department_id":8}`, http.StatusOK)
	var order workOrderResponse
	if err := json.Unmarshal(body, &order); err != nil || order.ID == 0 || order.ID == 999 ||
		order.OwnerID != mine.ActorID || order.DepartmentID != mine.DepartmentID || order.Writable == nil || !*order.Writable {
		t.Fatalf("create did not assign the actor's ownership: %s (%v)", body, err)
	}
	path := fmt.Sprintf("%s/%d", ordersAPI, order.ID)
	exampleRequest(t, app, other, http.MethodPost, ordersAPI,
		`{"title":"Another request","description":"Replace pump and valve"}`, http.StatusOK)
	for _, test := range []struct {
		keyword  string
		grant    aula.DataScopeGrant
		writable bool
	}{{"pump", mine, true}, {"valve", peer, false}} {
		var list struct {
			Data []workOrderResponse `json:"data"`
			Meta struct {
				Total int `json:"total"`
			} `json:"meta"`
		}
		body := exampleRequest(t, app, test.grant, http.MethodGet, ordersAPI+"?keyword="+test.keyword, "", http.StatusOK)
		if err := json.Unmarshal(body, &list); err != nil || len(list.Data) != 1 || list.Data[0].ID != order.ID || list.Meta.Total != 1 ||
			list.Data[0].Writable == nil || *list.Data[0].Writable != test.writable {
			t.Fatalf("scoped search for %q = %s (%v)", test.keyword, body, err)
		}
	}
	var readOnly workOrderResponse
	body = exampleRequest(t, app, peer, http.MethodGet, path, "", http.StatusOK)
	if err := json.Unmarshal(body, &readOnly); err != nil || readOnly.ID != order.ID || readOnly.Writable == nil || *readOnly.Writable {
		t.Fatalf("peer's read-only record = %s (%v)", body, err)
	}
	exampleRequest(t, app, peer, http.MethodPut, path, `{"description":"Unauthorized"}`, http.StatusNotFound)
	exampleRequest(t, app, other, http.MethodGet, path, "", http.StatusNotFound)
	exampleRequest(t, app, mine, http.MethodPut, path,
		`{"description":"Valve replaced","owner_id":52,"department_id":8}`, http.StatusOK)
	body = exampleRequest(t, app, mine, http.MethodGet, path, "", http.StatusOK)
	var edited workOrderResponse
	if err := json.Unmarshal(body, &edited); err != nil || edited.Title != "Pump request" || edited.Description != "Valve replaced" ||
		edited.OwnerID != mine.ActorID || edited.DepartmentID != mine.DepartmentID || edited.Writable == nil || !*edited.Writable {
		t.Fatalf("edit did not preserve ownership and untouched data: %s (%v)", body, err)
	}
	exampleRequest(t, app, mine, http.MethodDelete, path, "", http.StatusOK)
	exampleRequest(t, app, mine, http.MethodGet, path, "", http.StatusNotFound)
}

func newExampleApp(t *testing.T) *aula.App {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	db, err := aula.OpenDatabase(ctx, root, setup.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(root, "example.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(ctx) })
	app := aula.New().Database(db).Use(example.Module{})
	if err := app.Kit().SetDataScopeResolver(func(ctx context.Context, resource string) (aula.DataScopeGrant, error) {
		if info := auth.InfoFromContext(ctx); info != nil && resource == "example.work_order" {
			if grant, ok := info.Data["scope"].(aula.DataScopeGrant); ok {
				return grant, nil
			}
		}
		return aula.DataScopeGrant{}, aula.ErrDataScopeDenied
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.Freeze(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Runa().Shutdown(ctx) })
	return app
}

func exampleRequest(t *testing.T, app *aula.App, grant aula.DataScopeGrant, method, path, body string, wantStatus int) []byte {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	info := &auth.Info{Data: map[string]any{"permissions": []string{"*"}, "scope": grant}}
	res := httptest.NewRecorder()
	app.Kit().RouteRegistry().Handler().ServeHTTP(res, req.WithContext(auth.WithInfo(req.Context(), info)))
	if res.Code != wantStatus {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, res.Code, wantStatus, res.Body)
	}
	return res.Body.Bytes()
}
