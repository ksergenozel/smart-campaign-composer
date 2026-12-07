package approval

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smart-campaign-composer/backend/internal/testdb"
)

const segmentJSON = `{"city":"İstanbul","lookback_days":30}`

func TestApproveSavesIndependentCopies(t *testing.T) {
	handler := NewHandler(testdb.Connect(t, testdb.New(t)))
	first := approvedID(t, postApproval(handler, approvalJSON(segmentJSON, "Yeni SMS", "Yeni konu", "Yeni gövde")))
	second := approvedID(t, postApproval(handler, approvalJSON(segmentJSON, "Diğer SMS", "Yeni konu", "Yeni gövde")))
	if first == second {
		t.Fatal("two approvals have the same ID")
	}
	for id, sms := range map[string]string{first: "Yeni SMS", second: "Diğer SMS"} {
		got, err := handler.Get(t.Context(), id)
		if err != nil || got.Segment.City != "İstanbul" || got.Segment.LookbackDays != 30 ||
			got.Draft.SMS != sms || got.Draft.EmailSubject != "Yeni konu" || got.Draft.EmailBody != "Yeni gövde" {
			t.Fatalf("wrong snapshot for %s: %+v (error: %v)", id, got, err)
		}
	}
}

func TestApprovalSurvivesRestart(t *testing.T) {
	dsn := testdb.New(t)
	first := NewHandler(testdb.Connect(t, dsn))
	id := approvedID(t, postApproval(first, approvalJSON(segmentJSON, "Onaylı SMS", "Konu", "Gövde")))
	restarted := NewHandler(testdb.Connect(t, dsn))
	got, err := restarted.Get(t.Context(), id)
	if err != nil || got.Segment.City != "İstanbul" || got.Segment.LookbackDays != 30 ||
		got.Draft.SMS != "Onaylı SMS" || got.Draft.EmailSubject != "Konu" || got.Draft.EmailBody != "Gövde" {
		t.Fatalf("approval did not survive handler restart: %+v (error: %v)", got, err)
	}
}

func TestRejectInvalidApproval(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	handler := NewHandler(db)
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"blank sms", approvalJSON(segmentJSON, " ", "Subject", "Body"), 400},
		{"blank subject", approvalJSON(segmentJSON, "SMS", "", "Body"), 400},
		{"blank body", approvalJSON(segmentJSON, "SMS", "Subject", ""), 400},
		{"long sms", approvalJSON(segmentJSON, strings.Repeat("ş", 161), "Subject", "Body"), 400},
		{"long subject", approvalJSON(segmentJSON, "SMS", strings.Repeat("ş", 81), "Body"), 400},
		{"missing segment", approvalJSON("null", "SMS", "Subject", "Body"), 400},
		{"invalid window", approvalJSON(`{"city":"İstanbul","lookback_days":366}`, "SMS", "Subject", "Body"), 400},
		{"unsupported rule", approvalJSON(`{"city":"İstanbul","lookback_days":30,"operator":"or"}`, "SMS", "Subject", "Body"), 400},
		{"untrusted count", strings.TrimSuffix(approvalJSON(segmentJSON, "SMS", "Subject", "Body"), "}") + `,"match_count":3}`, 400},
		{"bad json", `{`, 400},
		{"trailing json", approvalJSON(segmentJSON, "SMS", "Subject", "Body") + `{}`, 400},
		{"oversized request", approvalJSON(segmentJSON, "SMS", "Subject", strings.Repeat("a", 1<<20)), 413},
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
	handler := NewHandler(testdb.Connect(t, testdb.New(t)))
	response := postApproval(handler, approvalJSON(segmentJSON, strings.Repeat("ş", 160), strings.Repeat("📨", 80), "Body"))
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

func approvalJSON(segment, sms, subject, body string) string {
	draft, err := json.Marshal(map[string]string{"sms": sms, "email_subject": subject, "email_body": body})
	if err != nil {
		panic(err)
	}
	return `{"segment":` + segment + `,"draft":` + string(draft) + `}`
}
