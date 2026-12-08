package workspace_test

import (
	"encoding/json"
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
	approvals := approval.NewHandler(db)
	mux.Handle("POST /api/approvals", approvals)
	delivery.NewHandler(db, approvals, delivery.NewMockProvider(db).Send).Register(mux)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO audience_previews(id,segment,reference_at) VALUES ('preview','{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}',now()); INSERT INTO campaigns(id,step,draft) VALUES ('demo','approval','{"brief":"Demo","preview":{"preview_id":"preview"},"completed":{"tr":{}},"edited":{"tr":{}}}')`); err != nil {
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
	r := call("GET", "/api/campaigns/demo", "", 200)
	if !strings.Contains(r.Body.String(), `"step":"delivery"`) || !strings.Contains(r.Body.String(), `"delivery_id":"`) {
		t.Fatal(r.Body.String())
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
