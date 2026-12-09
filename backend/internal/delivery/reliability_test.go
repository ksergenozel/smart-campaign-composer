package delivery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/storage"
	"smart-campaign-composer/backend/internal/testdb"
)

func TestAcceptedContentIsSkippedAcrossApprovals(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	worker, mux := testServer(t, db, []fixtureUser{
		{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true, SMSConsent: true},
	}, provider.Send)
	ids := []string{approve(t, mux, approvalBody), approve(t, mux, approvalBody)}
	var starts [2]*httptest.ResponseRecorder
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() { starts[i] = start(mux, id) })
	}
	wg.Wait()
	first := readStatus(t, starts[0], http.StatusAccepted)
	second := readStatus(t, starts[1], http.StatusAccepted)
	if first.DeliveryID == second.DeliveryID {
		t.Fatal("distinct approvals returned the same delivery")
	}
	runWorker(t, worker)
	first, second = waitForFinished(t, mux, first.DeliveryID), waitForFinished(t, mux, second.DeliveryID)
	if first.Sent+second.Sent != 2 || first.Skipped+second.Skipped != 2 || first.Failed+second.Failed != 0 {
		t.Fatalf("want 2 sent and 2 skipped, got %+v and %+v", first, second)
	}
	assertReceiptCount(t, db, 2)
	for _, change := range [][2]string{{"Approved subject", "New subject"}, {"Approved body", "New body"}, {"Approved SMS", "New SMS"}} {
		changed := strings.Replace(approvalBody, change[0], change[1], 1)
		third := readStatus(t, start(mux, approve(t, mux, changed)), http.StatusAccepted)
		if got := waitForFinished(t, mux, third.DeliveryID); got != (Status{DeliveryID: third.DeliveryID, JobCounts: JobCounts{Sent: 1, Skipped: 1}}) {
			t.Fatalf("changed content must be delivered: %+v", got)
		}
	}
	assertReceiptCount(t, db, 5)
}

func TestQueuedPersonalizedContentStaysFixedAndDeduplicates(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	observed := make(chan Message, 6)
	var retried bool
	provider.scenario = func(msg Message) mockOutcome {
		select {
		case observed <- msg:
		default:
			t.Error("unexpected provider calls")
		}
		if msg.Channel == "email" && msg.Body != "Approved body" && !retried {
			retried = true
			return mockTemporaryFailure
		}
		return mockSuccess
	}
	users := []fixtureUser{{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}}
	_, mux := testServer(t, db, users, provider.Send)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET first_name='Deniz', last_name='Öz' WHERE id='buyer'`); err != nil {
		t.Fatal(err)
	}
	personalized := strings.NewReplacer("Approved SMS", "Merhaba {{first_name}} {{last_name}}", "Approved subject", "Sayın {{last_name}}").Replace(approvalBody)
	plain := strings.NewReplacer("Approved SMS", "Merhaba Deniz Öz", "Approved subject", "Sayın Öz").Replace(approvalBody)
	first := readStatus(t, start(mux, approve(t, mux, plain)), 202)
	second := readStatus(t, start(mux, approve(t, mux, personalized)), 202)
	changed := strings.Replace(personalized, "Approved body", "Hello {{first_name}}", 1)
	third := readStatus(t, start(mux, approve(t, mux, changed)), 202)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET first_name='Ece',last_name='Demir' WHERE id='buyer'`); err != nil {
		t.Fatal(err)
	}
	worker, restarted := testServer(t, testdb.Connect(t, dsn), users, provider.Send)
	runWorker(t, worker)
	waitForStatus(t, restarted, Status{DeliveryID: first.DeliveryID, JobCounts: JobCounts{Sent: 2}})
	waitForStatus(t, restarted, Status{DeliveryID: second.DeliveryID, JobCounts: JobCounts{Skipped: 2}})
	waitForStatus(t, restarted, Status{DeliveryID: third.DeliveryID, JobCounts: JobCounts{Sent: 1, Skipped: 1}})
	assertReceiptCount(t, db, 3)
	if len(observed) != 4 {
		t.Fatalf("expected exactly four provider calls including one retry, got %d", len(observed))
	}
	var retries []Message
	for range 4 {
		msg := <-observed
		if msg.Channel == "email" && msg.Body != "Approved body" {
			retries = append(retries, msg)
		}
	}
	if len(retries) != 2 || retries[0].Attempt != 1 || retries[1].Attempt != 2 {
		t.Fatalf("expected attempts 1 and 2, got %+v", retries)
	}
	retries[0].Attempt = retries[1].Attempt
	if retries[0] != retries[1] || retries[0].Subject != "Sayın Öz" || retries[0].Body != "Hello Deniz" {
		t.Fatal("personalized content or job key changed after queueing")
	}
}

func TestReliabilityMigrationPreservesSentJobs(t *testing.T) {
	db := testdb.Connect(t, testdb.Empty(t))
	base, err := os.ReadFile("../storage/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{string(base), `
  INSERT INTO approvals (id, city, lookback_days, sms, email_subject, email_body)
  VALUES ('old-approval', 'İstanbul', 30, 'Approved SMS', 'Approved subject', 'Approved body');
  INSERT INTO deliveries (id, approval_id) VALUES ('old-delivery', 'old-approval');
  INSERT INTO delivery_jobs (delivery_id, recipient_id, channel, status)
  VALUES ('old-delivery', 'buyer', 'sms', 'sent');`,
	} {
		if _, err := db.ExecContext(t.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := storage.Migrate(t.Context(), db); err != nil {
			t.Fatal(err)
		}
	}
	worker, mux := testServer(t, db, []fixtureUser{
		{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
	}, NewMockProvider(db).Send)
	if got := readStatus(t, start(mux, "old-approval"), http.StatusAccepted); got != (Status{DeliveryID: "old-delivery", JobCounts: JobCounts{Sent: 1}}) {
		t.Fatalf("migration lost existing delivery: %+v", got)
	}
	second := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: second.DeliveryID, JobCounts: JobCounts{Skipped: 1}})
	assertReceiptCount(t, db, 0)
}

func TestProviderAcceptanceIsIdempotent(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockLostResponse }
	_, mux := testServer(t, db, []fixtureUser{
		{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
	}, provider.Send)
	initial := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	message := Message{UserID: "buyer", Channel: "sms", Body: "Approved SMS"}
	if err := db.QueryRowContext(t.Context(), `SELECT id FROM delivery_jobs WHERE delivery_id = $1`, initial.DeliveryID).Scan(&message.JobID); err != nil {
		t.Fatal(err)
	}
	if err := provider.Send(t.Context(), message); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected lost response: %v", err)
	}
	assertReceiptCount(t, db, 0)
	restarted := NewMockProvider(testdb.Connect(t, dsn))
	restarted.variableDelay = false
	restarted.delay = 0
	if accepted, err := restarted.Status(t.Context(), message.JobID); !accepted || err != nil {
		t.Fatalf("provider lost acceptance: %v (%v)", accepted, err)
	}
	if err := restarted.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}
	var acceptedCount int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM mock_provider_acceptances`).Scan(&acceptedCount); err != nil || acceptedCount != 1 {
		t.Fatalf("expected one provider acceptance, got %d (%v)", acceptedCount, err)
	}
	assertReceiptCount(t, db, 0)
}

func TestRetriesHonorBackoffAndLimit(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	calls := make(chan time.Time, 5)
	worker, mux := testServer(t, db, reliabilityUsers(), func(_ context.Context, _ Message) error {
		calls <- time.Now()
		return context.DeadlineExceeded
	})
	delivery := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	runWorker(t, worker)
	if got := waitForFinished(t, mux, delivery.DeliveryID); got.Failed != 1 || got.Sent != 0 {
		t.Fatalf("unexpected terminal status: %+v", got)
	}
	if len(calls) != 3 {
		t.Fatalf("want three calls, got %d", len(calls))
	}
	first, second, third := <-calls, <-calls, <-calls
	if second.Sub(first) < time.Second || third.Sub(second) < 2*time.Second {
		t.Fatalf("retry arrived early: %s and %s", second.Sub(first), third.Sub(second))
	}
}

func TestMockProvider429DoesNotBlockReadyEmail(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	var smsAttempts int
	provider.scenario = func(msg Message) mockOutcome {
		if msg.Channel == "sms" {
			smsAttempts++
			if smsAttempts == 1 {
				return mockRateLimited
			}
		}
		return mockSuccess
	}
	type event struct {
		channel string
		at      time.Time
		err     error
	}
	calls := make(chan event, 4)
	users := reliabilityUsers()
	users[0].EmailConsent = true
	worker, mux := testServer(t, db, users, func(ctx context.Context, msg Message) error {
		at := time.Now()
		err := provider.Send(ctx, msg)
		calls <- event{msg.Channel, at, err}
		return err
	})
	initial := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Sent: 2}})
	if len(calls) != 3 {
		t.Fatalf("want three calls, got %d", len(calls))
	}
	first, email := <-calls, <-calls
	if first.channel == "email" {
		first, email = email, first
	}
	retry := <-calls
	var limited *ProviderError
	if first.channel != "sms" || !errors.As(first.err, &limited) || limited.Status != 429 || limited.RetryAfter != 2*time.Second {
		t.Fatalf("missing 429 from mock: %+v", first)
	}
	if email.channel != "email" || email.err != nil || retry.channel != "sms" || retry.err != nil || retry.at.Sub(first.at) < limited.RetryAfter {
		t.Fatalf("unexpected call sequence: %+v / %+v / %+v", first, email, retry)
	}
	assertReceiptCount(t, db, 2)
}

func TestPermanentRejectionDoesNotSuppressLaterApprovedMessage(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	outcomes := make(chan mockOutcome, 1)
	outcomes <- mockRejected
	provider.scenario = func(Message) mockOutcome {
		select {
		case outcome := <-outcomes:
			return outcome
		default:
			return mockSuccess
		}
	}
	worker, mux := testServer(t, db, reliabilityUsers(), provider.Send)
	first := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: first.DeliveryID, JobCounts: JobCounts{Failed: 1}})
	var attempts int
	if err := db.QueryRowContext(t.Context(), `SELECT attempts FROM delivery_jobs WHERE delivery_id=$1`, first.DeliveryID).Scan(&attempts); err != nil || attempts != 1 {
		t.Fatalf("permanent rejection must use one call, got %d (%v)", attempts, err)
	}
	second := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	waitForStatus(t, mux, Status{DeliveryID: second.DeliveryID, JobCounts: JobCounts{Sent: 1}})
	assertReceiptCount(t, db, 1)
}

func TestRetriesSurviveRestart(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockLostResponse }
	_, mux := testServer(t, db, reliabilityUsers(), provider.Send)
	initial := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	var msg Message
	msg.UserID, msg.Channel, msg.Body = "buyer", "sms", "Approved SMS"
	if err := db.QueryRowContext(t.Context(), `UPDATE delivery_jobs SET status='processing', attempts=3, next_attempt_at=now()+interval '1 second' WHERE delivery_id=$1 RETURNING id`, initial.DeliveryID).Scan(&msg.JobID); err != nil {
		t.Fatal(err)
	}
	if err := provider.Send(t.Context(), msg); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected a lost response after acceptance: %v", err)
	}
	// The worker loses the response and exits before saving the result.
	restarted, mux := testServer(t, testdb.Connect(t, dsn), reliabilityUsers(), func(context.Context, Message) error {
		t.Error("worker must not start a fourth send")
		return errors.New("unexpected provider call")
	})
	if err := restarted.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	runWorker(t, restarted)
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Sent: 1}})
	assertReceiptCount(t, db, 1)
}

func TestPendingRetryKeepsBudgetAndDueTimeAcrossRestart(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	_, mux := testServer(t, db, reliabilityUsers(), MockSend)
	initial := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	var when time.Time
	if err := db.QueryRowContext(t.Context(), `UPDATE delivery_jobs SET attempts=2, next_attempt_at=now()+interval '1800 milliseconds' WHERE delivery_id=$1 RETURNING next_attempt_at`, initial.DeliveryID).Scan(&when); err != nil {
		t.Fatal(err)
	}
	calls := make(chan time.Time, 4)
	worker, mux := testServer(t, testdb.Connect(t, dsn), reliabilityUsers(), func(context.Context, Message) error {
		calls <- time.Now()
		return context.DeadlineExceeded
	})
	if err := worker.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Failed: 1}})
	if len(calls) != 1 {
		t.Fatalf("want 1 remaining attempt, got %d", len(calls))
	}
	if got := <-calls; got.Before(when) {
		t.Fatalf("retry at %s before due time %s", got, when)
	}
}

func TestChannelRateLimit(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	const count = 110
	users := make([]fixtureUser, 0, count+1)
	for i := range count {
		users = append(users, fixtureUser{ID: fmt.Sprintf("buyer-%d", i), City: "İstanbul", AddedToCartAt: fixtureTime,
			SMSConsent: true, EmailConsent: i > 0})
	}
	users = append(users, fixtureUser{ID: "last-email", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true})
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	var firstSMS atomic.Bool
	provider.scenario = func(msg Message) mockOutcome {
		if msg.Channel == "sms" && firstSMS.CompareAndSwap(false, true) {
			return mockTemporaryFailure
		}
		return mockSuccess
	}
	type event struct {
		jobID   int64
		channel string
		at      time.Time
		err     error
	}
	calls := make(chan event, 2*count+3)
	worker, mux := testServer(t, db, users, func(ctx context.Context, msg Message) error {
		at := time.Now()
		err := provider.Send(ctx, msg)
		calls <- event{msg.JobID, msg.Channel, at, err}
		return err
	})
	initial := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	began := time.Now()
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Sent: 2 * count}})
	if len(calls) != 2*count+1 {
		t.Fatalf("unexpected call count: %d", len(calls))
	}
	byChannel := map[string][]event{}
	for len(calls) > 0 {
		call := <-calls
		if call.at.Sub(began) < time.Second {
			t.Fatalf("first-second restart guard is missing: %s", call.at.Sub(began))
		}
		byChannel[call.channel] = append(byChannel[call.channel], call)
	}
	for channel, events := range byChannel {
		sort.Slice(events, func(i, j int) bool { return events[i].at.Before(events[j].at) })
		for i := 100; i < len(events); i++ {
			if events[i].at.Sub(events[i-100].at) < time.Second {
				t.Fatalf("over 100 %s calls in one second", channel)
			}
		}
	}
	sms, email := byChannel["sms"], byChannel["email"]
	if len(sms) != count+1 || len(email) != count || !email[0].at.Before(sms[len(sms)-1].at) {
		t.Fatal("channel counts or independent scheduling are wrong")
	}
	var temporary *ProviderError
	if !errors.As(sms[0].err, &temporary) || temporary.Status != 503 {
		t.Fatalf("expected a temporary mock failure, got %v", sms[0].err)
	}
	var repeats int
	for _, event := range sms[1:] {
		if event.jobID == sms[0].jobID {
			repeats++
			if event.err != nil || event.at.Sub(sms[0].at) < time.Second {
				t.Fatalf("temporary failure retry happened early or failed: %+v", event)
			}
		}
	}
	if repeats != 1 {
		t.Fatalf("want one retry with the same delivery key, got %d", repeats)
	}
	assertReceiptCount(t, db, 2*count)
}

func reliabilityUsers() []fixtureUser {
	return []fixtureUser{{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}}
}

func waitForFinished(t *testing.T, mux http.Handler, id string) Status {
	t.Helper()
	deadline := time.Now().Add(12 * time.Second)
	for {
		got := status(t, mux, id)
		if got.Queued+got.Processing+got.Retrying == 0 {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatalf("delivery did not finish: %+v", got)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func assertReceiptCount(t *testing.T, db *sql.DB, want int) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM provider_receipts`).Scan(&count); err != nil || count != want {
		t.Fatalf("want %d receipts, got %d (%v)", want, count, err)
	}
}
