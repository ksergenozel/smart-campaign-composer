package delivery

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/testdb"
)

var fixtureTime = time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)

const approvalBody = `{"preview_id":"istanbul","routing":{"direct_languages":["tr"],"remaining":"","include_unknown":false},"drafts":[{"language":"tr","draft":{"sms":"Approved SMS","email_subject":"Approved subject","email_body":"Approved body"}}]}`

func TestStartQueuesOnlyConsentingMatchesFromApprovedSnapshot(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	release := make(chan struct{})
	sent := make(chan Message, 2)
	handler, mux := testServer(t, db, []fixtureUser{
		{ID: "sms-user", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "email-user", City: "İstanbul", AddedToCartAt: fixtureTime.AddDate(0, 0, -30), EmailConsent: true},
		{ID: "no-consent", City: "İstanbul", AddedToCartAt: fixtureTime},
		{ID: "outside", City: "Ankara", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true},
		{ID: "purchased", City: "İstanbul", AddedToCartAt: fixtureTime, PurchasedAt: fixtureTime, SMSConsent: true},
	}, func(ctx context.Context, message Message) error {
		select {
		case <-release:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case sent <- message:
			return nil
		default:
			t.Error("unexpected extra provider call")
			return errors.New("extra provider call")
		}
	})
	runWorker(t, handler)
	id := approve(t, mux, approvalBody)
	approve(t, mux, strings.ReplaceAll(approvalBody, "Approved", "Newer"))
	initial := readStatus(t, start(mux, id), http.StatusAccepted)
	if initial != (Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Queued: 2}}) || status(t, mux, initial.DeliveryID) != initial {
		t.Fatalf("unexpected queued state: %+v", initial)
	}
	close(release)
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Sent: 2}})
	wants := map[string]Message{
		"email": {UserID: "email-user", Channel: "email", Subject: "Approved subject", Body: "Approved body"},
		"sms":   {UserID: "sms-user", Channel: "sms", Body: "Approved SMS"},
	}
	for range 2 {
		select {
		case got := <-sent:
			if got.JobID <= 0 {
				t.Fatalf("missing delivery key: %+v", got)
			}
			want := wants[got.Channel]
			delete(wants, got.Channel)
			want.JobID = got.JobID
			want.Attempt = 1
			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		default:
			t.Fatal("missing sent message")
		}
	}
}

func TestConcurrentStartsShareOneDelivery(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	users := []fixtureUser{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}}
	_, first := testServer(t, db, users, MockSend)
	_, second := testServer(t, testdb.Connect(t, dsn), users, MockSend)
	id := approve(t, first, approvalBody)
	var wait sync.WaitGroup
	var responses [8]*httptest.ResponseRecorder
	servers := []*http.ServeMux{first, second}
	for i := range responses {
		wait.Go(func() { responses[i] = start(servers[i%len(servers)], id) })
	}
	wait.Wait()
	initial := readStatus(t, responses[0], http.StatusAccepted)
	for _, response := range responses {
		if got := readStatus(t, response, http.StatusAccepted); got != (Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Queued: 2}}) {
			t.Fatalf("unexpected duplicate start: %+v", got)
		}
	}
	worker, restarted := testServer(t, testdb.Connect(t, dsn), users, MockSend)
	if got := status(t, restarted, initial.DeliveryID); got != initial {
		t.Fatalf("delivery did not survive restart: %+v", got)
	}
	runWorker(t, worker)
	finished := Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Sent: 2}}
	waitForStatus(t, restarted, finished)
	if got := readStatus(t, start(restarted, id), http.StatusAccepted); got != finished {
		t.Fatalf("restart created another delivery: %+v", got)
	}
}

func TestLegacyApprovalRequiresNewPreview(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, nil, MockSend)
	for _, sql := range []string{
		`INSERT INTO approvals (id,city,lookback_days,sms,email_subject,email_body) VALUES ('old-new','İstanbul',30,'SMS','Subject','Body'),('old-started','İstanbul',30,'SMS','Subject','Body')`,
		`INSERT INTO deliveries (id,approval_id) VALUES ('old-delivery','old-started')`,
		`INSERT INTO delivery_jobs (delivery_id,recipient_id,channel,status,body) VALUES ('old-delivery','demo-1','sms','sent','SMS')`,
	} {
		if _, err := db.ExecContext(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}
	if r := start(mux, "old-new"); r.Code != http.StatusConflict {
		t.Fatalf("want fresh preview: %d %s", r.Code, r.Body)
	}
	if got := readStatus(t, start(mux, "old-started"), http.StatusAccepted); got != (Status{DeliveryID: "old-delivery", JobCounts: JobCounts{Sent: 1}}) {
		t.Fatalf("old delivery lost: %+v", got)
	}
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM delivery_jobs`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("unexpected jobs: %d (%v)", count, err)
	}
}

func TestDeliveryUsesApprovedReferenceAndConsent(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, []fixtureUser{
		{ID: "cart-sms", City: "İstanbul", AddedToCartAt: fixtureTime.Add(-time.Hour), SMSConsent: true},
		{ID: "cart-email", City: "İstanbul", AddedToCartAt: fixtureTime.Add(-time.Hour), EmailConsent: true},
	}, MockSend)
	preview := audience.NewPreviewHandler(slog.New(slog.DiscardHandler), db, audience.GenerateCatalogSegment, func() time.Time { return fixtureTime })
	raw, _ := json.Marshal(map[string]string{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."})
	r := request(preview, http.MethodPost, "/api/audience/preview", string(raw))
	var result struct {
		ID    string `json:"preview_id"`
		Count int    `json:"match_count"`
	}
	if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &result) != nil || result.ID == "" || result.Count != 2 {
		t.Fatalf("wrong preview: %d %s", r.Code, r.Body)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET sms_opt_in=false WHERE id='cart-sms'; UPDATE users SET sms_opt_in=true,phone=NULL WHERE id='cart-email'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `INSERT INTO events (id,user_id,type,occurred_at) VALUES ('after-preview','cart-email','purchase',$1)`, fixtureTime.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	id := approve(t, mux, strings.Replace(approvalBody, `"istanbul"`, `"`+result.ID+`"`, 1))
	got := readStatus(t, start(mux, id), http.StatusAccepted)
	if got.Queued != 1 {
		t.Fatalf("want only one permitted job: %+v", got)
	}
	var recipient, channel string
	if err := db.QueryRowContext(t.Context(), `SELECT recipient_id,channel FROM delivery_jobs WHERE delivery_id=$1`, got.DeliveryID).Scan(&recipient, &channel); err != nil || recipient != "cart-email" || channel != "email" {
		t.Fatalf("bad job: %s %s (%v)", recipient, channel, err)
	}
}

func TestStartRechecksPersonalizationBeforeWritingJobs(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, []fixtureUser{
		{ID: "first", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "second", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
	}, MockSend)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET last_name='Öz'`); err != nil {
		t.Fatal(err)
	}
	sms := strings.Repeat("ş", 157) + " {{last_name}}"
	id := approve(t, mux, strings.Replace(approvalBody, "Approved SMS", sms, 1))
	for _, tc := range []struct{ update, code string }{
		{`UPDATE users SET last_name='Özdemir' WHERE id='second'`, "length_limit"},
		{`UPDATE users SET last_name=NULL WHERE id='second'`, "missing_name"},
	} {
		if _, err := db.ExecContext(t.Context(), tc.update); err != nil {
			t.Fatal(err)
		}
		r := start(mux, id)
		if r.Code != 422 || !strings.Contains(r.Body.String(), `"code":"`+tc.code+`"`) || strings.Contains(r.Body.String(), "Özdemir") {
			t.Fatalf("want safe rejection, got %d %s", r.Code, r.Body)
		}
		var count int
		if err := db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM deliveries)+(SELECT count(*) FROM delivery_jobs)+(SELECT count(*) FROM provider_receipts)`).Scan(&count); err != nil || count != 0 {
			t.Fatalf("invalid start left rows: %d (%v)", count, err)
		}
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET sms_opt_in=false WHERE id='second'`); err != nil {
		t.Fatal(err)
	}
	if got := readStatus(t, start(mux, id), 202); got.Queued != 1 {
		t.Fatalf("recipient without current consent must not block valid jobs: %+v", got)
	}
}

func TestStartRequiresLanguageApprovalForLegacyContent(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, nil, MockSend)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO approvals (id,preview_id,sms,email_subject,email_body) VALUES ('legacy-template','istanbul','Hello {{first_name}}','Subject','Body')`); err != nil {
		t.Fatal(err)
	}
	if r := start(mux, "legacy-template"); r.Code != 409 || !strings.Contains(r.Body.String(), `"code":"language_routing_required"`) {
		t.Fatalf("want fresh approval, got %d %s", r.Code, r.Body)
	}
}

func TestEnqueueIsAtomic(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, []fixtureUser{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}}, MockSend)
	if _, err := db.ExecContext(t.Context(), `ALTER TABLE delivery_jobs ADD CHECK (channel <> 'email')`); err != nil {
		t.Fatal(err)
	}
	response := start(mux, approve(t, mux, approvalBody))
	if response.Code != http.StatusServiceUnavailable || strings.Contains(response.Body.String(), "delivery_id") {
		t.Fatalf("expected failed start: %d %s", response.Code, response.Body)
	}
	var deliveries, jobs int
	if err := db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM deliveries), (SELECT count(*) FROM delivery_jobs)`).Scan(&deliveries, &jobs); err != nil {
		t.Fatal(err)
	}
	if deliveries != 0 || jobs != 0 {
		t.Fatalf("partial delivery: %d deliveries, %d jobs", deliveries, jobs)
	}
}

func TestWorkerRecoversPendingJobs(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	users := []fixtureUser{
		{ID: "new", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "interrupted", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "finished", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true},
	}
	_, first := testServer(t, db, users, MockSend)
	initial := readStatus(t, start(first, approve(t, first, approvalBody)), http.StatusAccepted)
	if _, err := db.ExecContext(t.Context(), `UPDATE delivery_jobs SET status = CASE recipient_id WHEN 'finished' THEN 'sent' ELSE 'processing' END WHERE recipient_id IN ('finished', 'interrupted')`); err != nil {
		t.Fatal(err)
	}
	worker, restarted := testServer(t, testdb.Connect(t, dsn), users, func(ctx context.Context, msg Message) error {
		if msg.UserID != "new" {
			t.Errorf("unexpected repeat send: %+v", msg)
		}
		return MockSend(ctx, msg)
	})
	if err := worker.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	runWorker(t, worker)
	waitForStatus(t, restarted, Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Sent: 2, Uncertain: 1}})
	var state string
	if err := db.QueryRowContext(t.Context(), `SELECT status FROM delivery_jobs WHERE recipient_id = 'interrupted'`).Scan(&state); err != nil || state != "uncertain" {
		t.Fatalf("interrupted job state: %q (%v)", state, err)
	}
}

func TestWorkerRecoversFromTemporaryStorageError(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	users := []fixtureUser{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}}
	worker, mux := testServer(t, db, users, MockSend)
	initial := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	if _, err := db.ExecContext(t.Context(), `ALTER TABLE delivery_jobs RENAME TO paused_jobs`); err != nil {
		t.Fatal(err)
	}
	runWorker(t, worker)
	if got := request(mux, http.MethodGet, "/api/deliveries/"+initial.DeliveryID, ""); got.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 while storage is unavailable, got %d", got.Code)
	}
	time.Sleep(150 * time.Millisecond)
	if _, err := db.ExecContext(t.Context(), `ALTER TABLE paused_jobs RENAME TO delivery_jobs`); err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Sent: 1}})
}

func TestDatabaseUnavailable(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, nil, MockSend)
	id := approve(t, mux, approvalBody)
	delivery := readStatus(t, start(mux, id), http.StatusAccepted)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for _, response := range []*httptest.ResponseRecorder{
		request(mux, http.MethodPost, "/api/approvals", approvalBody),
		start(mux, id),
		request(mux, http.MethodGet, "/api/deliveries/"+delivery.DeliveryID, ""),
	} {
		var body map[string]string
		if response.Code != http.StatusServiceUnavailable || json.Unmarshal(response.Body.Bytes(), &body) != nil || len(body) != 1 || !strings.HasSuffix(body["error"], "storage is unavailable.") {
			t.Errorf("expected generic 503: %d %s", response.Code, response.Body)
		}
	}
}

func TestRejectInvalidStartAndUnknownDelivery(t *testing.T) {
	_, mux := testServer(t, testdb.Connect(t, testdb.New(t)), nil, MockSend)
	for _, tc := range []struct {
		body string
		want int
	}{
		{`{}`, 400}, {`{"approval_id":" "}`, 400}, {`{`, 400},
		{`{"approval_id":"missing","draft":{}}`, 400},
		{`{"approval_id":"missing"}{}`, 400},
		{`{"approval_id":"missing"}`, 404},
	} {
		response := request(mux, http.MethodPost, "/api/deliveries", tc.body)
		if response.Code != tc.want || strings.Contains(response.Body.String(), "delivery_id") {
			t.Errorf("for %s want %d without delivery ID; got %d %s", tc.body, tc.want, response.Code, response.Body)
		}
	}
	if response := request(mux, http.MethodGet, "/api/deliveries/missing", ""); response.Code != 404 {
		t.Fatalf("unknown delivery: got %d", response.Code)
	}
}

func TestNoRecipientsAndProviderFailure(t *testing.T) {
	worker, mux := testServer(t, testdb.Connect(t, testdb.New(t)), []fixtureUser{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true}}, func(context.Context, Message) error {
		return errors.New("provider rejected the message")
	})
	emptyID := approve(t, mux, strings.Replace(approvalBody, "istanbul", "ankara", 1))
	empty := readStatus(t, start(mux, emptyID), http.StatusAccepted)
	if empty != (Status{DeliveryID: empty.DeliveryID}) || status(t, mux, empty.DeliveryID) != empty || readStatus(t, start(mux, emptyID), http.StatusAccepted) != empty {
		t.Fatalf("no eligible recipients: %+v", empty)
	}
	runWorker(t, worker)
	failed := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	waitForStatus(t, mux, Status{DeliveryID: failed.DeliveryID, JobCounts: JobCounts{Failed: 1}})
}

type testProvider struct {
	send   func(context.Context, Message) error
	status func(context.Context, int64) (bool, error)
}

func (p testProvider) Send(ctx context.Context, m Message) error          { return p.send(ctx, m) }
func (p testProvider) Status(ctx context.Context, id int64) (bool, error) { return p.status(ctx, id) }

func testServer(t *testing.T, db *sql.DB, users []fixtureUser, send func(context.Context, Message) error, loggers ...*slog.Logger) (*Handler, *http.ServeMux) {
	logger := slog.New(slog.DiscardHandler)
	if len(loggers) > 0 {
		logger = loggers[0]
	}
	approvals := approval.NewHandler(logger, db)
	mux := http.NewServeMux()
	mux.Handle("POST /api/approvals", approvals)
	seedDeliveryFixtures(t, db, users)
	handler := NewHandler(logger, db, approvals, testProvider{send: send, status: NewMockProvider(db).Status})
	handler.Register(mux)
	return handler, mux
}

type fixtureUser struct {
	ID, City                   string
	SMSConsent, EmailConsent   bool
	AddedToCartAt, PurchasedAt time.Time
}

func seedDeliveryFixtures(t *testing.T, db *sql.DB, users []fixtureUser) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), `INSERT INTO audience_previews (id,segment,reference_at,sms_eligible_count,email_eligible_count) VALUES
 ('istanbul','{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":30}},{"event":"purchase","op":"not_exists","window":{"type":"last_days","days":30}}]}',$1,$2,$2),
 ('ankara','{"conditions":[{"field":"city","op":"eq","values":["Ankara"]}]}',$1,$2,$2) ON CONFLICT DO NOTHING`, fixtureTime, len(users)); err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		if _, err := db.ExecContext(t.Context(), `INSERT INTO users (id,first_name,city,phone,email,sms_opt_in,email_opt_in,preferred_language) VALUES ($1,'Demo',$2,'+12025550100','demo@example.invalid',$3,$4,'tr') ON CONFLICT DO NOTHING`, u.ID, u.City, u.SMSConsent, u.EmailConsent); err != nil {
			t.Fatal(err)
		}
		for _, e := range []struct {
			kind string
			at   time.Time
		}{{"cart_add", u.AddedToCartAt}, {"purchase", u.PurchasedAt}} {
			if e.at.IsZero() {
				continue
			}
			at := e.at
			if at.Equal(fixtureTime) {
				at = at.Add(-time.Microsecond)
			}
			if _, err := db.ExecContext(t.Context(), `INSERT INTO events (id,user_id,type,occurred_at) VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING`, u.ID+"-"+e.kind, u.ID, e.kind, at); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func MockSend(ctx context.Context, _ Message) error {
	return wait(ctx, 600*time.Millisecond)
}

func runWorker(t *testing.T, handler *Handler) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.Run(t.Context())
	}()
	t.Cleanup(func() {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("worker did not stop")
		}
	})
}

func waitForStatus(t *testing.T, mux http.Handler, want Status) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := status(t, mux, want.DeliveryID)
		if got == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("want %+v; got %+v", want, got)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func approve(t *testing.T, mux http.Handler, body string) string {
	t.Helper()
	response := request(mux, http.MethodPost, "/api/approvals", body)
	var result struct {
		ID string `json:"approval_id"`
	}
	if response.Code != http.StatusCreated || json.Unmarshal(response.Body.Bytes(), &result) != nil || result.ID == "" {
		t.Fatalf("approval failed: %d %s", response.Code, response.Body)
	}
	return result.ID
}

func start(mux http.Handler, id string) *httptest.ResponseRecorder {
	return request(mux, http.MethodPost, "/api/deliveries", `{"approval_id":"`+id+`"}`)
}

func status(t *testing.T, mux http.Handler, id string) Status {
	t.Helper()
	return readStatus(t, request(mux, http.MethodGet, "/api/deliveries/"+id, ""), http.StatusOK)
}

func readStatus(t *testing.T, response *httptest.ResponseRecorder, code int) Status {
	t.Helper()
	var result Status
	if response.Code != code || json.Unmarshal(response.Body.Bytes(), &result) != nil || result.DeliveryID == "" {
		t.Fatalf("want %d with delivery status; got %d %s", code, response.Code, response.Body)
	}
	return result
}

func request(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body)))
	return response
}
