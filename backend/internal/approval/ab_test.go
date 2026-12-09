package approval

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"smart-campaign-composer/backend/internal/testdb"
)

const abApproval = `{"preview_id":"fixture-preview","routing":{"direct_languages":["tr"],"remaining":"fallback","fallback_language":"en","include_unknown":false},"ab_test":true,"drafts":[{"language":"tr","variant":"A","draft":{"sms":"A SMS","email_subject":"Konu","email_body":"Gövde"}},{"language":"tr","variant":"B","draft":{"sms":"B SMS","email_subject":"Konu","email_body":"Gövde"}},{"language":"en","variant":"A","draft":{"sms":"Hello, A","email_subject":"Subject A","email_body":"Body A"}},{"language":"en","variant":"B","draft":{"sms":"Hello, B","email_subject":"Subject B","email_body":"Body B"}}]}`

func TestApproveABContent(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	insertPreview(t, db)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users (id, first_name, city, phone, email, sms_opt_in, email_opt_in, preferred_language)
		VALUES ('demo','Demo','İstanbul','+12025550101','demo@example.invalid',true,true,'it')`); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
	for _, tc := range []struct {
		name, body, code string
		status           int
	}{
		{"missing", strings.Replace(abApproval, `,{"language":"en","variant":"B","draft":{"sms":"Hello, B","email_subject":"Subject B","email_body":"Body B"}}`, "", 1), "", 400},
		{"extra", strings.Replace(abApproval, `"drafts":[`, `"drafts":[{"language":"fr","variant":"A","draft":{"sms":"Bonjour","email_subject":"Sujet","email_body":"Texte"}},`, 1), "", 400},
		{"duplicate", strings.Replace(abApproval, `"variant":"B"`, `"variant":"A"`, 1), "", 400},
		{"same", strings.Replace(abApproval, `"B SMS"`, `"A SMS"`, 1), "identical_variants", 400},
		{"invalid", strings.Replace(abApproval, `"variant":"B"`, `"variant":"C"`, 1), "", 400},
		{"not enabled", strings.Replace(abApproval, `"ab_test":true`, `"ab_test":false`, 1), "", 400},
		{"B fallback SMS 161", strings.Replace(abApproval, "Hello, B", strings.Repeat("é", 156)+" {{first_name}}", 1), "length_limit", 422},
		{"B fallback subject 81", strings.Replace(abApproval, "Subject B", strings.Repeat("é", 76)+" {{first_name}}", 1), "length_limit", 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := postApproval(handler, tc.body)
			if res.Code != tc.status || (tc.code != "" && !strings.Contains(res.Body.String(), tc.code)) {
				t.Fatalf("want %d %s; got %d %s", tc.status, tc.code, res.Code, res.Body)
			}
			if tc.code == "length_limit" {
				field := "email_subject"
				if strings.Contains(tc.name, "SMS") {
					field = "sms"
				}
				var details map[string]any
				if err := json.Unmarshal(res.Body.Bytes(), &details); err != nil || details["field"] != field || details["language"] != "en" || details["variant"] != "B" {
					t.Fatalf("missing field, language or variant: %s (%v)", res.Body, err)
				}
			}
		})
	}
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM approvals`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected requests created %d approvals (%v)", count, err)
	}
	res := postApproval(handler, abApproval)
	id := approvedID(t, res)
	var lengths Lengths
	if err := json.Unmarshal(res.Body.Bytes(), &lengths); err != nil || lengths.SMS == nil || *lengths.SMS != len("Hello, A") || lengths.Subject == nil || *lengths.Subject != len("Subject B") {
		t.Fatalf("unexpected fallback lengths: %s (%v)", res.Body, err)
	}
	copy := NewHandler(slog.New(slog.DiscardHandler), testdb.Connect(t, dsn))
	snapshot, err := copy.Get(t.Context(), id)
	if err != nil || snapshot.Content == nil {
		t.Fatalf("approval not persisted: %+v (%v)", snapshot, err)
	}
	data, err := json.Marshal(snapshot.Content)
	if err != nil || !strings.Contains(string(data), `"ab_test":true`) || !strings.Contains(string(data), `"language":"en","variant":"B"`) || !strings.Contains(string(data), `"fallback_language":"en"`) {
		t.Fatalf("persisted content changed: %s (%v)", data, err)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET sms_opt_in=false, email_opt_in=false`); err != nil {
		t.Fatal(err)
	}
	res = postApproval(handler, abApproval)
	if res.Code != http.StatusCreated || !strings.Contains(res.Body.String(), `"max_sms_chars":null`) {
		t.Fatalf("expected approval with no eligible recipients: %d %s", res.Code, res.Body)
	}
}
