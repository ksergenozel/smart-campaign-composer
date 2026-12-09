package delivery

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

const routedApproval = `{"preview_id":"istanbul","routing":{"direct_languages":["tr","fr"],"remaining":"fallback","fallback_language":"en","include_unknown":false},"drafts":[{"language":"tr","draft":{"sms":"Merhaba {{first_name}}","email_subject":"Türkçe konu","email_body":"Türkçe gövde"}},{"language":"fr","draft":{"sms":"Bonjour {{first_name}}","email_subject":"Sujet français","email_body":"Texte français"}},{"language":"en","draft":{"sms":"Hello {{first_name}}","email_subject":"English subject","email_body":"English body"}}]}`

func TestDeliveryUsesApprovedRecipientLanguage(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	users := []fixtureUser{
		{ID: "turkish", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "french", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true},
		{ID: "italian", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "unknown", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true},
	}
	_, mux := testServer(t, db, users, NewMockProvider(db).Send)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET preferred_language = CASE id WHEN 'turkish' THEN 'tr' WHEN 'french' THEN 'fr' WHEN 'italian' THEN 'it' END`); err != nil {
		t.Fatal(err)
	}
	direct := map[string]string{"turkish/sms": "/Merhaba Demo", "french/email": "Sujet français/Texte français"}
	fallback := map[string]string{"turkish/sms": "/Merhaba Demo", "french/email": "Sujet français/Texte français", "italian/sms": "/Hello Demo"}
	var skip struct {
		PreviewID string                       `json:"preview_id"`
		Routing   map[string]any               `json:"routing"`
		Drafts    []map[string]json.RawMessage `json:"drafts"`
	}
	if err := json.Unmarshal([]byte(routedApproval), &skip); err != nil {
		t.Fatal(err)
	}
	delete(skip.Routing, "fallback_language")
	skip.Routing["remaining"] = "skip"
	skip.Drafts = skip.Drafts[:2]
	skipBody, err := json.Marshal(skip)
	if err != nil {
		t.Fatal(err)
	}
	checkJobs := func(id string, want map[string]string) {
		t.Helper()
		rows, err := db.QueryContext(t.Context(), `SELECT recipient_id, channel, subject, body FROM delivery_jobs WHERE delivery_id = $1`, id)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		got := map[string]string{}
		for rows.Next() {
			var recipient, channel, subject, body string
			if err := rows.Scan(&recipient, &channel, &subject, &body); err != nil {
				t.Fatal(err)
			}
			got[recipient+"/"+channel] = subject + "/" + body
		}
		if err := rows.Err(); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("jobs = %v; want %v (%v)", got, want, err)
		}
	}
	for _, tc := range []struct {
		body string
		want map[string]string
	}{
		{routedApproval, fallback},
		{string(skipBody), direct},
		{strings.Replace(routedApproval, `"include_unknown":false`, `"include_unknown":true`, 1), map[string]string{"turkish/sms": "/Merhaba Demo", "french/email": "Sujet français/Texte français", "italian/sms": "/Hello Demo", "unknown/email": "English subject/English body"}},
	} {
		delivery := readStatus(t, start(mux, approve(t, mux, tc.body)), http.StatusAccepted)
		checkJobs(delivery.DeliveryID, tc.want)
	}
	fresh := strings.Replace(routedApproval, "Hello {{first_name}}", "Scheduled {{first_name}}", 1)
	due := futureSchedule(t, db)
	planned := readSchedule(t, schedule(mux, approve(t, mux, fresh), due.Format(time.RFC3339)), http.StatusAccepted, due)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET preferred_language = 'fr', first_name = 'Changed' WHERE id = 'italian'`); err != nil {
		t.Fatal(err)
	}
	fallback["italian/sms"] = "/Scheduled Demo"
	checkJobs(planned.DeliveryID, fallback)
	assertScheduleWaiting(t, db, planned.DeliveryID, due, 3)
}

func TestLanguageChangesRequireReviewedRoutingOrLength(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, []fixtureUser{{ID: "sample", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}}, NewMockProvider(db).Send)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET preferred_language = 'tr'`); err != nil {
		t.Fatal(err)
	}
	withoutFallback := `{"preview_id":"istanbul","routing":{"direct_languages":["tr"],"remaining":"","include_unknown":false},"drafts":[{"language":"tr","draft":{"sms":"Hi","email_subject":"Subject","email_body":"Body"}}]}`
	uncovered := approve(t, mux, withoutFallback)
	long := strings.Replace(routedApproval, "Hello {{first_name}}", strings.Repeat("é", 156)+" {{first_name}}", 1)
	overflow := approve(t, mux, long)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET preferred_language = 'it'`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, code string
		status   int
	}{{uncovered, "language_routing_required", 409}, {overflow, "length_limit", 422}} {
		r := start(mux, tc.id)
		if r.Code != tc.status || !strings.Contains(r.Body.String(), tc.code) {
			t.Fatalf("want %d %s, got %d %s", tc.status, tc.code, r.Code, r.Body)
		}
	}
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM deliveries) + (SELECT count(*) FROM delivery_jobs) + (SELECT count(*) FROM provider_receipts)`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected starts created work: %d (%v)", count, err)
	}
}
