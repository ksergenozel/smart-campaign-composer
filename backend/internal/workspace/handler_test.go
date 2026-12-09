package workspace_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/delivery"
	"smart-campaign-composer/backend/internal/testdb"
	"smart-campaign-composer/backend/internal/workspace"
)

func TestCampaignRejectsSupersededApprovalAndLocksAfterDelivery(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	mux := http.NewServeMux()
	workspace.Register(mux, db, false)
	approvals := approval.NewHandler(slog.New(slog.DiscardHandler), db)
	mux.Handle("POST /api/approvals", approvals)
	delivery.NewHandler(slog.New(slog.DiscardHandler), db, approvals, delivery.NewMockProvider(db)).Register(mux)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO audience_previews(id,segment,reference_at,sms_eligible_count,email_eligible_count) VALUES ('preview','{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}',now(),0,0); INSERT INTO campaigns(id,step,draft) VALUES ('demo','approval','{"brief":"Demo","preview":{"preview_id":"preview"},"completed":{"tr":{}},"edited":{"tr":{}}}')`); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRecorder()
		mux.ServeHTTP(r, httptest.NewRequest(method, path, strings.NewReader(body)))
		if r.Code != want {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, want, r.Code, r.Body)
		}
		return r
	}
	approve := func(version string) string {
		t.Helper()
		r := call("POST", "/api/approvals", `{"preview_id":"preview","campaign_id":"demo","campaign_version":`+version+`,"routing":{"direct_languages":["tr"]},"drafts":[{"language":"tr","draft":{"sms":"Hi","email_subject":"Subject","email_body":"Body"}}]}`, 201)
		var response struct {
			ID string `json:"approval_id"`
		}
		if err := json.Unmarshal(r.Body.Bytes(), &response); err != nil || response.ID == "" {
			t.Fatalf("invalid approval response: %s", r.Body)
		}
		return response.ID
	}
	first := approve("1")
	call("PUT", "/api/campaigns/demo", `{"version":2,"title":"New","step":"approval","draft":{"brief":"Edited","preview":{"preview_id":"preview"},"completed":{"tr":{}},"edited":{"tr":{}}}}`, 200)
	call("POST", "/api/deliveries", `{"approval_id":"`+first+`"}`, 409)
	second := approve("3")
	call("POST", "/api/deliveries", `{"approval_id":"`+second+`"}`, 202)
	call("POST", "/api/deliveries", `{"approval_id":"`+second+`"}`, 202)
	call("PUT", "/api/campaigns/demo", `{"version":5,"title":"Changed","step":"brief","draft":{"brief":"Changed"}}`, 409)
	call("DELETE", "/api/campaigns/demo?version=5", "", 409)
	r := call("GET", "/api/campaigns/demo", "", 200)
	if !strings.Contains(r.Body.String(), `"step":"delivery"`) || !strings.Contains(r.Body.String(), `"delivery_id":"`) {
		t.Fatal(r.Body.String())
	}
}

func TestDeleteOnlyCurrentDraft(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	mux := http.NewServeMux()
	workspace.Register(mux, db, false)
	approvals := approval.NewHandler(slog.New(slog.DiscardHandler), db)
	mux.Handle("POST /api/approvals", approvals)
	delivery.NewHandler(slog.New(slog.DiscardHandler), db, approvals, delivery.NewMockProvider(db)).Register(mux)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO audience_previews(id,segment,reference_at,sms_eligible_count,email_eligible_count) VALUES ('delete-preview','{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}',now(),0,0);
 INSERT INTO campaigns(id,step,draft) VALUES ('deletable','approval','{"brief":"Demo","preview":{"preview_id":"delete-preview"},"completed":{"tr":{}},"edited":{"tr":{}}}'),('neighbor','brief','{}')`); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRecorder()
		mux.ServeHTTP(r, httptest.NewRequest(method, path, strings.NewReader(body)))
		if r.Code != want {
			t.Fatalf("%s %s: wanted %d, got %d %s", method, path, want, r.Code, r.Body)
		}
		return r
	}
	const path = "/api/campaigns/deletable"
	const approvalInput = `{"preview_id":"delete-preview","campaign_id":"deletable","campaign_version":1,"routing":{"direct_languages":["tr"]},"drafts":[{"language":"tr","draft":{"sms":"Hi","email_subject":"Subject","email_body":"Body"}}]}`
	r := call("POST", "/api/approvals", approvalInput, 201)
	var saved struct {
		ID string `json:"approval_id"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &saved); err != nil || saved.ID == "" {
		t.Fatal(r.Body.String())
	}
	call("DELETE", path+"?version=2", "", 409)
	call("PUT", path, `{"version":2,"title":"Edited","step":"brief","draft":{"brief":"Changed"}}`, 200)
	call("DELETE", path+"?version=2", "", 409)
	call("DELETE", path+"?version=3", "", 204)
	call("GET", path, "", 404)
	call("PUT", path, `{"version":4,"title":"Stale","step":"brief","draft":{"brief":"Changed"}}`, 409)
	call("POST", "/api/approvals", strings.Replace(approvalInput, `"campaign_version":1`, `"campaign_version":4`, 1), 409)
	if r := call("POST", "/api/deliveries", `{"approval_id":"`+saved.ID+`"}`, 409); !strings.Contains(r.Body.String(), "campaign_changed") {
		t.Fatal(r.Body.String())
	}
	if r := call("GET", "/api/campaigns", "", 200); strings.Contains(r.Body.String(), "deletable") || !strings.Contains(r.Body.String(), "neighbor") {
		t.Fatal(r.Body.String())
	}
	var n int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM approvals WHERE id=$1`, saved.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("approval history was lost: %d %v", n, err)
	}
}

func TestCampaignResumesWithVersionGuard(t *testing.T) {
	dsn := testdb.New(t)
	mux := http.NewServeMux()
	workspace.Register(mux, testdb.Connect(t, dsn), false)
	request := func(mux *http.ServeMux, method, path, body string, want int) map[string]any {
		t.Helper()
		r := httptest.NewRecorder()
		mux.ServeHTTP(r, httptest.NewRequest(method, path, strings.NewReader(body)))
		var result map[string]any
		if r.Code != want || json.Unmarshal(r.Body.Bytes(), &result) != nil {
			t.Fatalf("%s %s: wanted %d, got %d %s", method, path, want, r.Code, r.Body)
		}
		return result
	}
	config := request(mux, "GET", "/api/workspace/config", "", 200)
	if config["mode"] != "demo" {
		t.Fatal(config)
	}
	created := request(mux, "POST", "/api/campaigns", "{}", 201)
	if created["title"] != "" {
		t.Fatalf("new campaign title should be blank: %v", created)
	}
	path := "/api/campaigns/" + created["id"].(string)
	request(mux, "PUT", path, `{"version":1,"title":"Sepet","step":"approval","draft":{"brief":"İlk taslak"}}`, 400)
	saved := request(mux, "PUT", path, `{"version":1,"title":"Sepet","step":"brief","draft":{"brief":"İlk taslak"}}`, 200)
	if saved["version"] != float64(2) {
		t.Fatal(saved)
	}
	request(mux, "PUT", path, `{"version":1,"title":"Stale","step":"brief","draft":{"brief":"Eski sekme"}}`, 409)
	restarted := http.NewServeMux()
	workspace.Register(restarted, testdb.Connect(t, dsn), true)
	loaded := request(restarted, "GET", path, "", 200)
	if loaded["title"] != "Sepet" || loaded["step"] != "brief" || loaded["draft"].(map[string]any)["brief"] != "İlk taslak" {
		t.Fatal(loaded)
	}
	list := request(restarted, "GET", "/api/campaigns", "", 200)
	if len(list["campaigns"].([]any)) != 1 {
		t.Fatal(list)
	}
	request(restarted, "PUT", path, `{"version":2,"title":"  ","step":"brief","draft":{"brief":"İlk taslak"}}`, 200)
	if got := request(restarted, "GET", path, "", 200); got["title"] != "" {
		t.Fatalf("cleared campaign title should remain blank: %v", got)
	}
}
