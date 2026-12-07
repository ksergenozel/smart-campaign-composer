package delivery

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

const approvalBody = `{"segment":{"city":"İstanbul","lookback_days":30},"draft":{"sms":"Approved SMS","email_subject":"Approved subject","email_body":"Approved body"}}`

func TestStartQueuesOnlyConsentingMatchesFromApprovedSnapshot(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	release := make(chan struct{})
	sent := make(chan Message, 2)
	handler, mux := testServer(db, []audience.User{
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
	if initial != (Status{DeliveryID: initial.DeliveryID, Queued: 2}) || status(t, mux, initial.DeliveryID) != initial {
		t.Fatalf("unexpected queued state: %+v", initial)
	}
	close(release)
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, Sent: 2})
	for _, want := range []Message{
		{UserID: "sms-user", Channel: "sms", Body: "Approved SMS"},
		{UserID: "email-user", Channel: "email", Subject: "Approved subject", Body: "Approved body"},
	} {
		select {
		case got := <-sent:
			if got.JobID <= 0 {
				t.Fatalf("missing delivery key: %+v", got)
			}
			want.JobID = got.JobID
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
	users := []audience.User{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}}
	_, first := testServer(db, users, MockSend)
	_, second := testServer(testdb.Connect(t, dsn), users, MockSend)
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
		if got := readStatus(t, response, http.StatusAccepted); got != (Status{DeliveryID: initial.DeliveryID, Queued: 2}) {
			t.Fatalf("unexpected duplicate start: %+v", got)
		}
	}
	worker, restarted := testServer(testdb.Connect(t, dsn), users, MockSend)
	if got := status(t, restarted, initial.DeliveryID); got != initial {
		t.Fatalf("delivery did not survive restart: %+v", got)
	}
	runWorker(t, worker)
	finished := Status{DeliveryID: initial.DeliveryID, Sent: 2}
	waitForStatus(t, restarted, finished)
	if got := readStatus(t, start(restarted, id), http.StatusAccepted); got != finished {
		t.Fatalf("restart created another delivery: %+v", got)
	}
}

func TestEnqueueIsAtomic(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(db, []audience.User{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}}, MockSend)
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
	users := []audience.User{
		{ID: "new", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "interrupted", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "finished", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true},
	}
	_, first := testServer(db, users, MockSend)
	initial := readStatus(t, start(first, approve(t, first, approvalBody)), http.StatusAccepted)
	if _, err := db.ExecContext(t.Context(), `UPDATE delivery_jobs SET status = CASE recipient_id WHEN 'finished' THEN 'sent' ELSE 'processing' END WHERE recipient_id IN ('finished', 'interrupted')`); err != nil {
		t.Fatal(err)
	}
	worker, restarted := testServer(testdb.Connect(t, dsn), users, func(ctx context.Context, msg Message) error {
		if msg.UserID != "new" {
			t.Errorf("unexpected repeat send: %+v", msg)
		}
		return MockSend(ctx, msg)
	})
	if err := worker.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	runWorker(t, worker)
	waitForStatus(t, restarted, Status{DeliveryID: initial.DeliveryID, Sent: 2, Failed: 1})
	var state string
	if err := db.QueryRowContext(t.Context(), `SELECT status FROM delivery_jobs WHERE recipient_id = 'interrupted'`).Scan(&state); err != nil || state != "uncertain" {
		t.Fatalf("interrupted job state: %q (%v)", state, err)
	}
}

func TestWorkerRecoversFromTemporaryStorageError(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	users := []audience.User{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}}
	worker, mux := testServer(db, users, MockSend)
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
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, Sent: 1})
}

func TestDatabaseUnavailable(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(db, nil, MockSend)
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
	_, mux := testServer(testdb.Connect(t, testdb.New(t)), nil, MockSend)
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
	worker, mux := testServer(testdb.Connect(t, testdb.New(t)), []audience.User{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true}}, func(context.Context, Message) error {
		return errors.New("provider rejected the message")
	})
	emptyID := approve(t, mux, strings.Replace(approvalBody, "İstanbul", "Ankara", 1))
	empty := readStatus(t, start(mux, emptyID), http.StatusAccepted)
	if empty != (Status{DeliveryID: empty.DeliveryID}) || status(t, mux, empty.DeliveryID) != empty || readStatus(t, start(mux, emptyID), http.StatusAccepted) != empty {
		t.Fatalf("no eligible recipients: %+v", empty)
	}
	runWorker(t, worker)
	failed := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	waitForStatus(t, mux, Status{DeliveryID: failed.DeliveryID, Failed: 1})
}

func testServer(db *sql.DB, users []audience.User, send func(context.Context, Message) error) (*Handler, *http.ServeMux) {
	approvals := approval.NewHandler(db)
	mux := http.NewServeMux()
	mux.Handle("POST /api/approvals", approvals)
	handler := NewHandler(db, approvals, users, func() time.Time { return fixtureTime }, send)
	handler.Register(mux)
	return handler, mux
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
