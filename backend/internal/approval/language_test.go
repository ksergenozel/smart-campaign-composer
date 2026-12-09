package approval

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestApproveLanguageRouting(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	insertPreview(t, db)
	if _, err := db.ExecContext(t.Context(), `
	INSERT INTO users (id,first_name,city,phone,email,sms_opt_in,email_opt_in,preferred_language) VALUES
	('localized','Demo','İstanbul','+12025550101',NULL,true,false,'tr'),
	('fallback','Name','İstanbul','+12025550102',NULL,true,false,'it'),
	('unknown','Demo','İstanbul',NULL,'unknown@example.invalid',false,true,NULL)`); err != nil {
		t.Fatal(err)
	}
	const route = `"routing":{"direct_languages":["tr"],"remaining":"fallback","fallback_language":"en","include_unknown":false}`
	const tr = `{"language":"tr","draft":{"sms":"%35 indirim","email_subject":"Konu","email_body":"500 TL indirim"}}`
	const en = `{"language":"en","draft":{"sms":"Hello {{first_name}}","email_subject":"Subject","email_body":"Body"}}`
	body := `{"preview_id":"fixture-preview",` + route + `,"drafts":[` + tr + `,` + en + `]}`
	handler := NewHandler(slog.New(slog.DiscardHandler), db)
	for _, tc := range []struct {
		name, body, code string
		status           int
	}{
		{"unaddressed group", strings.Replace(strings.Replace(body, `"remaining":"fallback","fallback_language":"en"`, `"remaining":""`, 1), `,`+en, "", 1), "language_routing_required", 409},
		{"unsupported language", strings.Replace(body, `"fallback_language":"en"`, `"fallback_language":"xx"`, 1), "", 400},
		{"extra draft", strings.Replace(body, tr, tr+`,`+strings.Replace(tr, `"tr"`, `"fr"`, 1), 1), "", 400},
		{"missing draft", strings.Replace(body, `,`+en, "", 1), "", 400},
		{"duplicate draft", strings.Replace(body, en, en+`,`+en, 1), "", 400},
		{"unknown without fallback", strings.Replace(strings.Replace(strings.Replace(body, `"remaining":"fallback","fallback_language":"en"`, `"remaining":"skip"`, 1), `"include_unknown":false`, `"include_unknown":true`, 1), `,`+en, "", 1), "", 400},
		{"fallback overflow", strings.Replace(body, "Hello {{first_name}}", strings.Repeat("é", 156)+" {{first_name}}", 1), "length_limit", 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := postApproval(handler, tc.body)
			if r.Code != tc.status || (tc.code != "" && !strings.Contains(r.Body.String(), tc.code)) {
				t.Fatalf("want %d %s, got %d %s", tc.status, tc.code, r.Code, r.Body)
			}
		})
	}
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM approvals`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected approvals saved: %d (%v)", count, err)
	}
	response := postApproval(handler, body)
	id := approvedID(t, response)
	approved, err := handler.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if approved.Content == nil || len(approved.Content.Drafts) != 2 || approved.Content.Drafts[0].Language != "tr" || approved.Content.Drafts[0].Draft.SMS != "%35 indirim" || approved.Content.Drafts[0].Draft.EmailBody != "500 TL indirim" {
		t.Fatal("marketer-edited offers were not saved")
	}
	var result struct {
		Delivery []struct {
			Language *string `json:"language"`
			Target   *string `json:"target_language"`
			SMS      int     `json:"sms_eligible_count"`
			Email    int     `json:"email_eligible_count"`
		} `json:"language_routes"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || len(result.Delivery) != 3 {
		t.Fatalf("expected language routing at approval: %s (%v)", response.Body, err)
	}
	if it := result.Delivery[0]; it.Language == nil || *it.Language != "it" || it.Target == nil || *it.Target != "en" || it.SMS != 1 || it.Email != 0 {
		t.Fatalf("wrong routing for Italian: %s", response.Body)
	}
	if unknown := result.Delivery[2]; unknown.Language != nil || unknown.Target != nil || unknown.SMS != 0 || unknown.Email != 1 {
		t.Fatalf("wrong routing for unknown language: %s", response.Body)
	}
}
