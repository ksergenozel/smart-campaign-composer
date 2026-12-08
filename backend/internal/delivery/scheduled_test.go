package delivery

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestScheduleDelivery(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, scheduledUsers(), NewMockProvider(db).Send)
	due := futureSchedule(t, db)
	value := due.In(time.FixedZone("+03", 3*60*60)).Format(time.RFC3339)
	id := approve(t, mux, approvalBody)
	delivery := readSchedule(t, schedule(mux, id, value), http.StatusAccepted, due)
	if delivery.Queued != 2 {
		t.Fatalf("expected two queued jobs: %+v", delivery)
	}
	readSchedule(t, request(mux, http.MethodGet, "/api/deliveries/"+delivery.DeliveryID, ""), http.StatusOK, due)
	assertScheduleWaiting(t, db, delivery.DeliveryID, due, 2)

	emptyID := approve(t, mux, strings.Replace(approvalBody, "istanbul", "ankara", 1))
	empty := readSchedule(t, schedule(mux, emptyID, value), http.StatusAccepted, due)
	if empty.JobCounts != (JobCounts{}) {
		t.Fatalf("expected no work for empty schedule: %+v", empty)
	}
	assertScheduleWaiting(t, db, empty.DeliveryID, due, 0)

	immediate := start(mux, approve(t, mux, approvalBody))
	if got := readStatus(t, immediate, http.StatusAccepted); got.Queued != 2 || strings.Contains(immediate.Body.String(), `"scheduled_at"`) {
		t.Fatalf("immediate start changed: %s", immediate.Body)
	}
}

func TestRejectInvalidSchedule(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, scheduledUsers(), NewMockProvider(db).Send)
	id := approve(t, mux, approvalBody)
	for _, value := range []string{`"2000-01-01T00:00:00Z"`, `"2099-12-10T09:00:00"`, `"not a time"`, `""`, `null`, `1`} {
		response := request(mux, http.MethodPost, "/api/deliveries", `{"approval_id":"`+id+`","scheduled_at":`+value+`}`)
		var body map[string]string
		if response.Code != http.StatusBadRequest || json.Unmarshal(response.Body.Bytes(), &body) != nil || body["code"] != "invalid_schedule" || body["error"] == "" {
			t.Errorf("for %s expected invalid_schedule with explanation; got %d %s", value, response.Code, response.Body)
		}
	}
	var deliveries, jobs, receipts int
	if err := db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM deliveries), (SELECT count(*) FROM delivery_jobs), (SELECT count(*) FROM provider_receipts)`).Scan(&deliveries, &jobs, &receipts); err != nil || deliveries+jobs+receipts != 0 {
		t.Fatalf("invalid requests left deliveries=%d jobs=%d receipts=%d: %v", deliveries, jobs, receipts, err)
	}
	due := futureSchedule(t, db)
	if got := schedule(mux, "missing", due.Format(time.RFC3339)); got.Code != http.StatusNotFound {
		t.Errorf("unknown approval: got %d %s", got.Code, got.Body)
	}
	readSchedule(t, schedule(mux, id, due.Format(time.RFC3339)), http.StatusAccepted, due)
}

func TestConcurrentSchedulesKeepFirstDelivery(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, scheduledUsers(), NewMockProvider(db).Send)
	id := approve(t, mux, approvalBody)
	first := futureSchedule(t, db)
	second := first.Add(time.Hour)
	var wg sync.WaitGroup
	var responses [2]*httptest.ResponseRecorder
	for i, due := range []time.Time{first, second} {
		wg.Go(func() { responses[i] = schedule(mux, id, due.Format(time.RFC3339)) })
	}
	wg.Wait()
	var rowID string
	var recorded time.Time
	if err := db.QueryRowContext(t.Context(), `SELECT id, scheduled_at FROM deliveries WHERE approval_id = $1`, id).Scan(&rowID, &recorded); err != nil {
		t.Fatal(err)
	}
	if !recorded.Equal(first) && !recorded.Equal(second) {
		t.Fatalf("unexpected plan: %s", recorded)
	}
	for _, response := range responses {
		if got := readSchedule(t, response, http.StatusAccepted, recorded); got.DeliveryID != rowID || got.Queued != 2 {
			t.Fatalf("unexpected replay: %+v", got)
		}
	}
	assertScheduleWaiting(t, db, rowID, recorded, 2)
	past := first.Add(-48 * time.Hour)
	if _, err := db.ExecContext(t.Context(), `UPDATE deliveries SET scheduled_at = $1 WHERE id = $2`, past, rowID); err != nil {
		t.Fatal(err)
	}
	if got := readSchedule(t, schedule(mux, id, past.Format(time.RFC3339)), http.StatusAccepted, past); got.DeliveryID != rowID || got.Queued != 2 {
		t.Fatalf("past replay created new work: %+v", got)
	}
	readSchedule(t, start(mux, id), http.StatusAccepted, past)
}

func TestScheduledDeliveryWaitsAcrossRestart(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	_, mux := testServer(t, db, scheduledUsers(), NewMockProvider(db).Send)
	body := strings.Replace(approvalBody, "Approved SMS", "Hello {{first_name}}", 1)
	id := approve(t, mux, strings.Replace(body, "Approved subject", "Scheduled subject", 1))
	due := futureSchedule(t, db)
	planned := readSchedule(t, schedule(mux, id, due.Format(time.RFC3339)), http.StatusAccepted, due)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = testdb.Connect(t, dsn)
	worker, mux := testServer(t, db, nil, NewMockProvider(db).Send)
	if err := worker.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	readSchedule(t, request(mux, http.MethodGet, "/api/deliveries/"+planned.DeliveryID, ""), http.StatusOK, due)
	runWorker(t, worker)
	ready := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	waitForStatus(t, mux, Status{DeliveryID: ready.DeliveryID, JobCounts: JobCounts{Sent: 2}})
	assertScheduleWaiting(t, db, planned.DeliveryID, due, 2)
	seedDeliveryFixtures(t, db, []fixtureUser{{ID: "late", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}})
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET first_name = 'Changed', email_opt_in = false WHERE id IN ('sms', 'email')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE delivery_jobs SET next_attempt_at = clock_timestamp() WHERE delivery_id = $1`, planned.DeliveryID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := readSchedule(t, request(mux, http.MethodGet, "/api/deliveries/"+planned.DeliveryID, ""), http.StatusOK, due)
		if got.JobCounts == (JobCounts{Sent: 1, Skipped: 1}) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("expected one sent and one skipped: %+v", got)
		}
		time.Sleep(20 * time.Millisecond)
	}
	var user, payload string
	if err := db.QueryRowContext(t.Context(), `SELECT j.recipient_id, j.body FROM delivery_jobs j JOIN provider_receipts r ON r.job_id = j.id WHERE j.delivery_id = $1`, planned.DeliveryID).Scan(&user, &payload); err != nil || user != "sms" || payload != "Hello Demo" {
		t.Fatalf("expected accepted original payload to sms; got %s %q: %v", user, payload, err)
	}
	var skippedAttempts int
	if err := db.QueryRowContext(t.Context(), `SELECT attempts FROM delivery_jobs WHERE delivery_id = $1 AND channel = 'email'`, planned.DeliveryID).Scan(&skippedAttempts); err != nil || skippedAttempts != 0 {
		t.Fatalf("ineligible email used %d attempts: %v", skippedAttempts, err)
	}
}

func scheduledUsers() []fixtureUser {
	return []fixtureUser{
		{ID: "sms", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
		{ID: "email", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true},
	}
}

func futureSchedule(t *testing.T, db *sql.DB) time.Time {
	t.Helper()
	var now time.Time
	if err := db.QueryRowContext(t.Context(), `SELECT clock_timestamp()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	return now.UTC().Truncate(time.Second).Add(24 * time.Hour)
}

func schedule(mux http.Handler, id, value string) *httptest.ResponseRecorder {
	return request(mux, http.MethodPost, "/api/deliveries", `{"approval_id":"`+id+`","scheduled_at":"`+value+`"}`)
}

func readSchedule(t *testing.T, response *httptest.ResponseRecorder, code int, due time.Time) Status {
	t.Helper()
	got := readStatus(t, response, code)
	var wire struct {
		ScheduledAt string `json:"scheduled_at"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &wire); err != nil || wire.ScheduledAt != due.UTC().Format(time.RFC3339) {
		t.Fatalf("expected UTC plan %s; got %s: %v", due, response.Body, err)
	}
	return got
}

func assertScheduleWaiting(t *testing.T, db *sql.DB, id string, due time.Time, count int) {
	t.Helper()
	var stored time.Time
	var jobs, waiting, receipts int
	err := db.QueryRowContext(t.Context(), `SELECT d.scheduled_at, count(j.id),
		count(j.id) FILTER (WHERE j.status = 'queued' AND j.attempts = 0 AND j.next_attempt_at = d.scheduled_at),
		count(r.job_id) FROM deliveries d LEFT JOIN delivery_jobs j ON j.delivery_id = d.id
		LEFT JOIN provider_receipts r ON r.job_id = j.id WHERE d.id = $1 GROUP BY d.id`, id).Scan(&stored, &jobs, &waiting, &receipts)
	if err != nil || !stored.Equal(due) || jobs != count || waiting != count || receipts != 0 {
		t.Fatalf("expected %d untouched jobs due %s; got date=%s jobs=%d waiting=%d receipts=%d: %v", count, due, stored, jobs, waiting, receipts, err)
	}
}
