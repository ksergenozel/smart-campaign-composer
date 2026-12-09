package approval

import (
	"database/sql"
	"encoding/json"
	"log/slog"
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
	if _, err := db.ExecContext(t.Context(), `INSERT INTO audience_previews(id,segment,reference_at,sms_eligible_count,email_eligible_count) VALUES ($1,'{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}','2026-01-31T12:00:00Z',10,10)`, fixturePreviewID); err != nil {
		t.Fatal(err)
	}
}

func TestApprovalUsesStoredPreview(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO audience_previews(id,segment,reference_at,sms_eligible_count,email_eligible_count) VALUES ('stored','{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}','2026-01-31T12:00:00Z',0,0)`); err != nil {
		t.Fatal(err)
	}
	input := approvalJSON("stored", "Approved SMS", "Subject", "Body")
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
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
	first := approvedID(t, postApproval(handler, approvalJSON(fixturePreviewID, "Yeni SMS", "Yeni konu", "Yeni gövde")))
	second := approvedID(t, postApproval(handler, approvalJSON(fixturePreviewID, "Diğer SMS", "Yeni konu", "Yeni gövde")))
	if first == second {
		t.Fatal("two approvals have the same ID")
	}
	for id, sms := range map[string]string{first: "Yeni SMS", second: "Diğer SMS"} {
		got, err := handler.Get(t.Context(), id)
		if err != nil || got.PreviewID != fixturePreviewID ||
			got.Content == nil || len(got.Content.Drafts) != 1 || got.Content.Drafts[0].Draft.SMS != sms || got.Content.Drafts[0].Draft.EmailSubject != "Yeni konu" || got.Content.Drafts[0].Draft.EmailBody != "Yeni gövde" {
			t.Fatalf("wrong snapshot for %s: %+v (error: %v)", id, got, err)
		}
	}
}

func TestApprovalSurvivesRestart(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	insertPreview(t, db)
	first := NewHandler(slog.New(slog.DiscardHandler), db)
	id := approvedID(t, postApproval(first, approvalJSON(fixturePreviewID, "Onaylı SMS", "Konu", "Gövde")))
	restarted := NewHandler(slog.New(slog.DiscardHandler), testdb.Connect(t, dsn))
	got, err := restarted.Get(t.Context(), id)
	if err != nil || got.PreviewID != fixturePreviewID ||
		got.Content == nil || len(got.Content.Drafts) != 1 || got.Content.Drafts[0].Draft.SMS != "Onaylı SMS" || got.Content.Drafts[0].Draft.EmailSubject != "Konu" || got.Content.Drafts[0].Draft.EmailBody != "Gövde" {
		t.Fatalf("approval did not survive handler restart: %+v (error: %v)", got, err)
	}
}

func TestRejectInvalidApproval(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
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
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
	response := postApproval(handler, approvalJSON(fixturePreviewID, strings.Repeat("ş", 160), strings.Repeat("📨", 80), "Body"))
	approvedID(t, response)
}

func TestApprovalRejectsAttachedNamePlaceholder(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
	for _, tc := range []struct{ sms, subject, body, field string }{
		{"{{first_name}}'e", "Subject", "Body", "sms"},
		{"SMS", "Sayın{{first_name}}", "Body", "email_subject"},
		{"SMS", "Subject", "{{first_name}} {{last_name}}’a", "email_body"},
	} {
		payload := approvalJSON(fixturePreviewID, tc.sms, tc.subject, tc.body)
		for _, endpoint := range []http.HandlerFunc{handler.ServeHTTP, handler.Check} {
			r := postApproval(endpoint, payload)
			if r.Code != 400 || !strings.Contains(r.Body.String(), `"code":"name_placeholder_boundary"`) || !strings.Contains(r.Body.String(), `"field":"`+tc.field+`"`) {
				t.Fatalf("expected field-specific rejection for %s: %d %s", tc.field, r.Code, r.Body)
			}
		}
	}
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM approvals`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected approvals: %d (%v)", count, err)
	}
	approvedID(t, postApproval(handler, approvalJSON(fixturePreviewID, "Merhaba {{first_name}},", "Ömer'e yaz", "Sayın {{first_name}} {{last_name}},")))
}

func TestApprovalMeasuresEachEligibleRecipient(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO users (id,first_name,last_name,city,phone,email,sms_opt_in,email_opt_in,preferred_language) VALUES
		('a',repeat('ş',20),repeat('ö',5),'İstanbul','+12025550101',NULL,true,false,'tr'),
		('b',repeat('ş',5),repeat('ö',20),'İstanbul','+12025550102','b@example.invalid',true,true,'tr'),
		('c',repeat('ş',50),NULL,'İstanbul',NULL,NULL,true,true,'tr')`); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
	sms := strings.Repeat("ş", 133) + " {{first_name}} {{last_name}}"
	subject := strings.Repeat("ö", 68) + " {{first_name}} {{first_name}}"
	r := postApproval(handler, approvalJSON(fixturePreviewID, sms, subject, "Hi {{last_name}}"))
	id := approvedID(t, r)
	var result struct {
		SMS     *int `json:"max_sms_chars"`
		Subject *int `json:"max_email_subject_chars"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &result); err != nil || result.SMS == nil || *result.SMS != 160 || result.Subject == nil || *result.Subject != 80 {
		t.Fatalf("wrong channel maxima: %s (%v)", r.Body, err)
	}
	var saved string
	if err := db.QueryRowContext(t.Context(), `SELECT localized_content #>> '{drafts,0,draft,sms}' FROM approvals WHERE id=$1`, id).Scan(&saved); err != nil || saved != sms {
		t.Fatalf("approved template changed (%v)", err)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET email_opt_in=false`); err != nil {
		t.Fatal(err)
	}
	r = postApproval(handler, approvalJSON(fixturePreviewID, sms, subject, "Hi {{last_name}}"))
	approvedID(t, r)
	if !strings.Contains(r.Body.String(), `"max_email_subject_chars":null`) {
		t.Fatalf("want null for empty email channel: %s", r.Body)
	}
}

func TestCheckShowsPerDraftLengthsWithoutApproval(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users (id,first_name,last_name,city,phone,email,sms_opt_in,email_opt_in,preferred_language) VALUES ('one',repeat('A',10),'B','İstanbul','+12025550101',NULL,true,false,'tr'),('two','C',repeat('D',15),'İstanbul','+12025550102','two@example.invalid',true,true,'it')`); err != nil {
		t.Fatal(err)
	}
	payload := strings.Replace(abApproval, "Hello, B", strings.Repeat("é", 143)+" {{first_name}} {{last_name}}", 1)
	r := httptest.NewRecorder()
	NewHandler(slog.New(slog.DiscardHandler), db).Check(r, httptest.NewRequest(http.MethodPost, "/api/approvals/check", strings.NewReader(payload)))
	if r.Code != 422 || !strings.Contains(r.Body.String(), `"code":"length_limit"`) {
		t.Fatalf("expected overflow: %d %s", r.Code, r.Body)
	}
	var result struct {
		LengthsByDraft map[string]Lengths `json:"lengths_by_draft"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if b := result.LengthsByDraft["en-B"]; b.SMS == nil || *b.SMS != 161 || b.Subject == nil || *b.Subject != len("Subject B") {
		t.Fatalf("wrong fallback lengths: %s", r.Body)
	}
	if b := result.LengthsByDraft["tr-A"]; b.SMS == nil || *b.SMS != len("A SMS") || b.Subject != nil {
		t.Fatalf("wrong Turkish lengths: %s", r.Body)
	}
	ok := httptest.NewRecorder()
	NewHandler(slog.New(slog.DiscardHandler), db).Check(ok, httptest.NewRequest(http.MethodPost, "/api/approvals/check", strings.NewReader(abApproval)))
	if ok.Code != 200 || strings.Contains(ok.Body.String(), "approval_id") {
		t.Fatalf("unexpected valid check: %d %s", ok.Code, ok.Body)
	}
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM approvals)+(SELECT count(*) FROM deliveries)`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("check wrote records: %d %v", count, err)
	}
}

func TestApprovalRejectsMissingNameOrRenderedOverflow(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users (id,first_name,city,phone,sms_opt_in,preferred_language) VALUES ('a','Deniz','İstanbul','+12025550101',true,'tr')`); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
	for _, tc := range []struct{ sms, code, max string }{
		{"Sayın {{last_name}}", "missing_name", "null"},
		{strings.Repeat("ş", 155) + " {{first_name}}", "length_limit", "161"},
	} {
		r := postApproval(handler, approvalJSON(fixturePreviewID, tc.sms, "Subject", "Body"))
		if r.Code != 422 || !strings.Contains(r.Body.String(), `"code":"`+tc.code+`"`) || !strings.Contains(r.Body.String(), `"max_sms_chars":`+tc.max) || strings.Contains(r.Body.String(), "Deniz") {
			t.Fatalf("invalid personalized approval not rejected safely: %d %s", r.Code, r.Body)
		}
	}
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM approvals`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected approvals: %d (%v)", count, err)
	}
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
	return `{"preview_id":` + strconv.Quote(previewID) + `,"routing":{"direct_languages":["tr"],"remaining":"","include_unknown":false},"drafts":[{"language":"tr","draft":` + string(draft) + `}]}`
}
