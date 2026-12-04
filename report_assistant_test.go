package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duxweb/aula"
	"github.com/duxweb/aula-modules/ai"
	"github.com/duxweb/aula-modules/data"
	"github.com/duxweb/aula-modules/system"
	"github.com/duxweb/aula-modules/system/contract"
	"github.com/duxweb/aula/setup"
	"github.com/duxweb/runa/core"
)

const faqModelPrompt = "帮我建一个 FAQ 知识条目模型，含问题、分类、回答、是否置顶，发布到内容管理菜单下"

const queueReportPrompt = "用报表工具查一下最近 7 天队列任务各状态数量，并帮我保存成一张定时日报报表"

// This local provider chooses each tool from those exposed by the real assistant,
// then consumes its returned data before requesting the next tool.
func queueReportProvider(t *testing.T) *httptest.Server {
	t.Helper()
	filters := []map[string]any{{"field": "queued_at", "operator": "relative_date", "value": "last_7d"}}
	metrics := []map[string]string{{"alias": "jobs", "field": "*", "op": "count"}}
	group := []string{"status"}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Messages []struct {
				Role       string
				Content    string
				ToolCallID string `json:"tool_call_id"`
			}
			Tools []struct{ Function struct{ Name string } }
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || len(input.Messages) == 0 {
			t.Errorf("chat request: %v", err)
			http.Error(w, "invalid request", 400)
			return
		}
		last := input.Messages[len(input.Messages)-1]
		step := ""
		toolPrefix := "data_reports_"
		finalMessage := "已保存队列日报"
		var args any
		switch {
		case last.Role == "user" && last.Content == faqModelPrompt:
			step, toolPrefix = "collection_save", "data_"
			args = map[string]any{"collection": map[string]any{"name": "FAQ 知识条目", "slug": "faq", "kind": "collection", "title_field": "question", "publish": map[string]any{"enabled": true, "menu_parent": "data.models"}, "fields": []map[string]any{
				{"key": "question", "label": "问题", "type": "text", "required": true}, {"key": "category", "label": "分类", "type": "select", "options": []map[string]string{{"value": "general", "label": "通用"}}}, {"key": "answer", "label": "回答", "type": "textarea"}, {"key": "pinned", "label": "是否置顶", "type": "boolean"},
			}}}
		case last.Role == "tool" && last.ToolCallID == "collection_save":
			var saved struct {
				ID   uint64
				Path string
			}
			if e := json.Unmarshal([]byte(last.Content), &saved); e != nil || saved.ID == 0 || saved.Path != "/data/v/faq" {
				t.Errorf("saved CMS model: %s", last.Content)
			}
			finalMessage = "已创建 FAQ 模型"
		case last.Role == "user" && last.Content == queueReportPrompt:
			step, args = "datasets", struct{}{}
		case last.Role == "tool" && last.ToolCallID == "datasets":
			var catalog struct{ Items []aula.ReportDataset }
			if err := json.Unmarshal([]byte(last.Content), &catalog); err != nil {
				t.Errorf("dataset output: %v", err)
			}
			found := false
			for _, dataset := range catalog.Items {
				if dataset.Key == "system.queue_jobs" {
					found = true
				}
			}
			if !found {
				t.Error("queue dataset unavailable to assistant")
			}
			step = "query"
			args = map[string]any{"dataset_key": "system.queue_jobs", "mode": "summary", "group_by": group, "filters": filters, "metrics": metrics}
		case last.Role == "tool" && last.ToolCallID == "query":
			var result struct {
				Data struct {
					Rows []struct {
						Status string
						Jobs   int
					}
				}
			}
			if err := json.Unmarshal([]byte(last.Content), &result); err != nil {
				t.Errorf("query output: %v", err)
			}
			counts := map[string]int{}
			for _, row := range result.Data.Rows {
				counts[row.Status] = row.Jobs
			}
			if len(counts) != 2 || counts["succeeded"] != 2 || counts["failed"] != 1 {
				t.Errorf("last seven days queue status counts: %v, raw: %s", counts, last.Content)
			}
			step = "save"
			args = map[string]any{"definition": map[string]any{"dataset_key": "system.queue_jobs", "mode": "summary", "slug": "daily-queue-jobs", "name": "队列任务日报", "filters": filters, "summary": map[string]any{"group_by": group, "metrics": metrics}, "refresh": map[string]any{"mode": "scheduled", "cron_expr": "0 8 * * *", "timezone": "Asia/Shanghai"}}}
		case last.Role == "tool" && last.ToolCallID == "save":
			var saved struct {
				ID   uint64
				Slug string
			}
			if err := json.Unmarshal([]byte(last.Content), &saved); err != nil || saved.ID == 0 || saved.Slug != "daily-queue-jobs" {
				t.Errorf("saved tool result: %s, %v", last.Content, err)
			}
		default:
			t.Errorf("unexpected last message: %+v", last)
			http.Error(w, "unexpected message", 400)
			return
		}
		delta := map[string]any{"role": "assistant"}
		reason := "stop"
		if step == "" {
			delta["content"] = finalMessage
		} else {
			name := ""
			for _, tool := range input.Tools {
				if strings.HasPrefix(tool.Function.Name, toolPrefix+step+"_") {
					name = tool.Function.Name
					break
				}
			}
			if name == "" {
				t.Errorf("tool %s%s not exposed", toolPrefix, step)
				http.Error(w, "missing tool", 400)
				return
			}
			data, _ := json.Marshal(args)
			delta["tool_calls"] = []any{map[string]any{"index": 0, "id": step, "type": "function", "function": map[string]any{"name": name, "arguments": string(data)}}}
			reason = "tool_calls"
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, choice := range []map[string]any{{"index": 0, "delta": delta}, {"index": 0, "delta": map[string]any{}, "finish_reason": reason}} {
			chunk, _ := json.Marshal(map[string]any{"id": "report-chat", "object": "chat.completion.chunk", "model": "report-fixture", "choices": []any{choice}})
			fmt.Fprintf(w, "data: %s\n\n", chunk)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
}

func TestReportAssistantApprovesDailyQueueReport(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("AULA_AI_ENCRYPTION_KEY", "local-report-fixture")
	provider := queueReportProvider(t)
	t.Cleanup(provider.Close)
	ctx := context.Background()
	db, err := aula.OpenDatabase(ctx, root, setup.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(root, "agent.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(ctx) })
	app := aula.New().Database(db).Use(system.Module{}, ai.Module{}, data.Module{}).Frontend(aula.FrontendConfig{})
	if err := app.Freeze(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Runa().Shutdown(ctx) })
	const password = "Report-fixture-local-only"
	if _, err := aula.Request(ctx, app.Kit(), contract.CreateAdmin, contract.CreateAdminInput{Username: "report-agent", Password: password, Name: "Report admin"}); err != nil {
		t.Fatal(err)
	}
	var token string
	post := func(path string, input any) []byte {
		t.Helper()
		data, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/api/admin"+path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		app.Kit().RouteRegistry().Handler().ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	var login struct{ Data struct{ Token string } }
	if err := json.Unmarshal(post("/login", map[string]any{"username": "report-agent", "password": password}), &login); err != nil || login.Data.Token == "" {
		t.Fatalf("login: %v", err)
	}
	token = login.Data.Token
	createID := func(path string, input any) uint64 {
		t.Helper()
		raw := post(path, input)
		var result struct {
			ID   uint64
			Data struct{ ID uint64 }
		}
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		if result.ID != 0 {
			return result.ID
		}
		if result.Data.ID == 0 {
			t.Fatalf("creation at %s: %s", path, raw)
		}
		return result.Data.ID
	}
	providerID := createID("/ai/providers", map[string]any{"name": "Local report fixture", "protocol": "openai", "base_url": provider.URL + "/v1", "api_key": "test", "enabled": true})
	modelID := createID("/ai/models", map[string]any{"name": "Local report model", "model": "report-fixture", "kind": "chat", "provider_id": providerID, "enabled": true})
	assistantID := createID("/ai/assistants", map[string]any{"name": "Reports", "type": "admin", "instruction": "按用户要求调用报表工具", "model_id": modelID, "approval_mode": "auto", "enabled": true})
	for i, status := range []string{"succeeded", "succeeded", "failed", "expired"} {
		now := core.Now()
		queued := now
		if status == "expired" {
			queued = queued.AddDate(0, 0, -8)
		}
		_, err := db.Table("system_queue_jobs").Create(ctx, map[string]any{"job_id": fmt.Sprintf("fixture-%d", i), "queue": "data", "job_name": "fixture", "status": status, "queued_at": queued, "run_at": queued, "created_at": now, "updated_at": now, "payload": "{}", "error": ""})
		if err != nil {
			t.Fatal(err)
		}
	}
	const session = "scheduled-report-session"
	response := post("/ai/chat", map[string]any{"sessionId": session, "assistantId": assistantID, "approvalMode": "auto", "trigger": "submit-message", "messages": []any{map[string]any{"id": "u1", "role": "user", "parts": []any{map[string]any{"type": "text", "text": queueReportPrompt}}}}})
	var approvalID string
	for _, line := range strings.Split(string(response), "\n") {
		var part struct{ Type, ApprovalID, ToolCallID string }
		if strings.HasPrefix(line, "data: ") && json.Unmarshal([]byte(line[6:]), &part) == nil && part.Type == "tool-approval-request" && part.ToolCallID == "save" {
			approvalID = part.ApprovalID
		}
	}
	if approvalID == "" {
		t.Fatalf("missing save checkpoint: %s", response)
	}
	count := func() int64 {
		t.Helper()
		n, err := db.Table("data_reports").Where("slug", "daily-queue-jobs").Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(); n != 0 {
		t.Fatalf("%d reports written before approval", n)
	}
	response = post("/ai/chat", map[string]any{"sessionId": session, "assistantId": assistantID, "trigger": "approval-response", "approval": map[string]any{"approvalId": approvalID, "approved": true}})
	if !bytes.Contains(response, []byte("已保存队列日报")) || count() != 1 {
		t.Fatalf("resume result: %s", response)
	}
	reportRow, err := db.Table("data_reports").Where("slug", "daily-queue-jobs").First(ctx)
	if err != nil || reportRow["dataset_key"] != "system.queue_jobs" || !strings.Contains(fmt.Sprint(reportRow["refresh"]), `"mode":"scheduled"`) || !strings.Contains(fmt.Sprint(reportRow["refresh"]), `"cron_expr":"0 8 * * *"`) {
		t.Fatalf("persisted report: %+v, %v", reportRow, err)
	}
	t.Run("FAQ content model", func(t *testing.T) {
		const session = "faq-content-session"
		response := post("/ai/chat", map[string]any{"sessionId": session, "assistantId": assistantID, "approvalMode": "auto", "trigger": "submit-message", "messages": []any{map[string]any{"id": "faq1", "role": "user", "parts": []any{map[string]any{"type": "text", "text": faqModelPrompt}}}}})
		var approval string
		for _, line := range strings.Split(string(response), "\n") {
			var part struct{ Type, ApprovalID, ToolCallID string }
			if strings.HasPrefix(line, "data: ") && json.Unmarshal([]byte(line[6:]), &part) == nil && part.Type == "tool-approval-request" && part.ToolCallID == "collection_save" {
				approval = part.ApprovalID
			}
		}
		count := func() int64 {
			n, e := db.Table("data_collections").Where("slug", "faq").Count(ctx)
			if e != nil {
				t.Fatal(e)
			}
			return n
		}
		if approval == "" || count() != 0 {
			t.Fatalf("CMS approval missing or model written prematurely: %s", response)
		}
		response = post("/ai/chat", map[string]any{"sessionId": session, "assistantId": assistantID, "trigger": "approval-response", "approval": map[string]any{"approvalId": approval, "approved": true}})
		if count() != 1 || !bytes.Contains(response, []byte("已创建 FAQ 模型")) {
			t.Fatalf("approved CMS model: %s", response)
		}
		for path, want := range map[string]string{"/admin/manifest.json": "/data/v/faq", "/api/admin/data/specs/faq/list.json": "ListPage"} {
			req := httptest.NewRequest("GET", path, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			app.Kit().RouteRegistry().Handler().ServeHTTP(w, req)
			if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
				t.Fatalf("%s: %d %s", path, w.Code, w.Body)
			}
		}
	})

}
