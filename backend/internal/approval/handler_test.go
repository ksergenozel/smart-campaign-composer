package approval

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"smart-campaign-composer/backend/internal/testdb"
)

const fixturePreviewID = "fixture-preview"

func insertPreview(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), `INSERT INTO audience_previews(id,segment,reference_at) VALUES ($1,'{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}','2026-01-31T12:00:00Z')`, fixturePreviewID); err != nil {
		t.Fatal(err)
	}
}

func TestApprovalUsesStoredPreview(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	handler := NewHandler(db)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO audience_previews(id,segment,reference_at) VALUES ('stored','{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}','2026-01-31T12:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	input := `{"preview_id":"stored","draft":{"sms":"Approved SMS","email_subject":"Subject","email_body":"Body"}}`
	id := approvedID(t, postApproval(handler, input))
	var previewID string
	if err := db.QueryRowContext(t.Context(), `SELECT preview_id FROM approvals WHERE id=$1`, id).Scan(&previewID); err != nil || previewID != "stored" {
		t.Fatalf("wrong preview id %q (%v)", previewID, err)
	}
	if r := postApproval(handler, strings.Replace(input, "stored", "missing", 1)); r.Code != 404 {
		t.Fatalf("unknown preview: %d %s", r.Code, r.Body)
	}
	if r := postApproval(handler, `{"reference_at":"2026-02-01",`+input[1:]); r.Code != 400 {
		t.Fatalf("untrusted reference: %d %s", r.Code, r.Body)
	}
}

func TestApproveSavesIndependentCopies(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	handler := NewHandler(db)
	first := approvedID(t, postApproval(handler, approvalJSON(fixturePreviewID, "Yeni SMS", "Yeni konu", "Yeni gövde")))
	second := approvedID(t, postApproval(handler, approvalJSON(fixturePreviewID, "Diğer SMS", "Yeni konu", "Yeni gövde")))
	if first == second {
		t.Fatal("two approvals have the same ID")
	}
	for id, sms := range map[string]string{first: "Yeni SMS", second: "Diğer SMS"} {
		got, err := handler.Get(t.Context(), id)
		if err != nil || got.PreviewID != fixturePreviewID ||
			got.Draft.SMS != sms || got.Draft.EmailSubject != "Yeni konu" || got.Draft.EmailBody != "Yeni gövde" {
			t.Fatalf("wrong snapshot for %s: %+v (error: %v)", id, got, err)
		}
	}
}

func TestApprovalSurvivesRestart(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	insertPreview(t, db)
	first := NewHandler(db)
	id := approvedID(t, postApproval(first, approvalJSON(fixturePreviewID, "Onaylı SMS", "Konu", "Gövde")))
	restarted := NewHandler(testdb.Connect(t, dsn))
	got, err := restarted.Get(t.Context(), id)
	if err != nil || got.PreviewID != fixturePreviewID ||
		got.Draft.SMS != "Onaylı SMS" || got.Draft.EmailSubject != "Konu" || got.Draft.EmailBody != "Gövde" {
		t.Fatalf("approval did not survive handler restart: %+v (error: %v)", got, err)
	}
}

func TestRejectInvalidApproval(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	handler := NewHandler(db)
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"blank sms", approvalJSON(fixturePreviewID, " ", "Subject", "Body"), 400},
		{"blank subject", approvalJSON(fixturePreviewID, "SMS", "", "Body"), 400},
		{"blank body", approvalJSON(fixturePreviewID, "SMS", "Subject", ""), 400},
		{"long sms", approvalJSON(fixturePreviewID, strings.Repeat("ş", 161), "Subject", "Body"), 400},
		{"long subject", approvalJSON(fixturePreviewID, "SMS", strings.Repeat("ş", 81), "Body"), 400},
		{"missing segment", approvalJSON("", "SMS", "Subject", "Body"), 400},
		{"missing preview record", approvalJSON("missing", "SMS", "Subject", "Body"), 404},
		{"unsupported rule", `{"preview_id":"fixture-preview","segment":{"city":"İstanbul"},"draft":{"sms":"SMS","email_subject":"Subject","email_body":"Body"}}`, 400},
		{"untrusted count", strings.TrimSuffix(approvalJSON(fixturePreviewID, "SMS", "Subject", "Body"), "}") + `,"match_count":3}`, 400},
		{"bad json", `{`, 400},
		{"trailing json", approvalJSON(fixturePreviewID, "SMS", "Subject", "Body") + `{}`, 400},
		{"oversized request", approvalJSON(fixturePreviewID, "SMS", "Subject", strings.Repeat("a", 1<<20)), 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := postApproval(handler, tc.body)
			var count int
			if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM approvals").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if response.Code != tc.status || strings.Contains(response.Body.String(), "approval_id") || count != 0 {
				t.Fatalf("want %d without an approval; got %d %s (%d records)", tc.status, response.Code, response.Body, count)
			}
		})
	}
}

func TestApproveUnicodeLimits(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	handler := NewHandler(db)
	response := postApproval(handler, approvalJSON(fixturePreviewID, strings.Repeat("ş", 160), strings.Repeat("📨", 80), "Body"))
	approvedID(t, response)
}

func approvedID(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	var result struct {
		ID string `json:"approval_id"`
	}
	if response.Code != http.StatusCreated || json.Unmarshal(response.Body.Bytes(), &result) != nil || result.ID == "" {
		t.Fatalf("want 201 and an approval ID; got %d %s", response.Code, response.Body)
	}
	return result.ID
}

func postApproval(handler http.Handler, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/approvals", strings.NewReader(body)))
	return response
}

func approvalJSON(previewID, sms, subject, body string) string {
	draft, err := json.Marshal(map[string]string{"sms": sms, "email_subject": subject, "email_body": body})
	if err != nil {
		panic(err)
	}
	return `{"preview_id":` + strconv.Quote(previewID) + `,"draft":` + string(draft) + `}`
}
