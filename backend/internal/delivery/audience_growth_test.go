package delivery

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/testdb"
)

func TestAudienceGrowthStopsApprovalAndEnqueue(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, []fixtureUser{
		{ID: "sms", City: "İstanbul", SMSConsent: true, AddedToCartAt: fixtureTime},
		{ID: "email", City: "İstanbul", EmailConsent: true, AddedToCartAt: fixtureTime},
	}, nil)
	mux.Handle("POST /api/audience/preview", audience.NewDemoPreviewHandler(slog.New(slog.DiscardHandler), db, func() time.Time { return fixtureTime }))
	r := request(mux, http.MethodPost, "/api/audience/preview", `{"brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}`)
	var preview audience.Preview
	if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &preview) != nil || preview.ID == "" {
		t.Fatalf("preview: %d %s", r.Code, r.Body)
	}
	body := strings.Replace(approvalBody, `"istanbul"`, `"`+preview.ID+`"`, 1)
	exec := func(sql string) {
		t.Helper()
		if _, err := db.ExecContext(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}
	conflict := func(code int, body string) {
		t.Helper()
		if code != 409 || !strings.Contains(body, `"audience_growth"`) {
			t.Fatalf("expected growth rejection, got %d %s", code, body)
		}
	}
	exec(`UPDATE users SET sms_opt_in=true WHERE id='email'`)
	r = request(mux, http.MethodPost, "/api/approvals", body)
	conflict(r.Code, r.Body.String())
	exec(`UPDATE users SET sms_opt_in=false WHERE id='email'`)
	id := approve(t, mux, body)
	exec(`UPDATE users SET email_opt_in=true WHERE id='sms'; UPDATE users SET sms_opt_in=false WHERE id='sms'`)
	r = start(mux, id)
	conflict(r.Code, r.Body.String())
	var approvals, deliveries, jobs int
	if err := db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM approvals),(SELECT count(*) FROM deliveries),(SELECT count(*) FROM delivery_jobs)`).Scan(&approvals, &deliveries, &jobs); err != nil || approvals != 1 || deliveries != 0 || jobs != 0 {
		t.Fatalf("unexpected persisted counts %d/%d/%d (%v)", approvals, deliveries, jobs, err)
	}
	exec(`UPDATE users SET email_opt_in=false WHERE id='sms'`)
	r = start(mux, id)
	if r.Code != 202 || !strings.Contains(r.Body.String(), `"queued":1`) {
		t.Fatalf("shrink should enqueue one job: %d %s", r.Code, r.Body)
	}
	exec(`UPDATE users SET sms_opt_in=true,email_opt_in=true WHERE id='sms'`)
	// An existing delivery must still reopen even if its preview predates saved counts.
	exec(`UPDATE audience_previews SET sms_eligible_count=NULL,email_eligible_count=NULL`)
	again := start(mux, id)
	if again.Code != 202 || again.Body.String() != r.Body.String() {
		t.Fatalf("existing delivery changed: %d %s", again.Code, again.Body)
	}
	r = request(mux, http.MethodPost, "/api/approvals", body)
	if r.Code != 409 || !strings.Contains(r.Body.String(), `"audience_refresh_required"`) {
		t.Fatalf("expected a fresh preview: %d %s", r.Code, r.Body)
	}
}
