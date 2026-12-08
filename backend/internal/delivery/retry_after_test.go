package delivery

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestRetryAfterSurvivesWorkerStop(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	provider := NewMockProvider(db)
	provider.delay = 0
	if err := provider.ConfigureScenario("retry-and-reject"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var first Message
	var before time.Time
	var response error
	worker, mux := testServer(t, db, reliabilityUsers(), func(ctx context.Context, msg Message) error {
		first = msg
		if err := db.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&before); err != nil {
			response = err
		} else {
			response = provider.Send(ctx, msg)
		}
		cancel()
		return response
	})
	id := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
	done := make(chan struct{})
	go func() {
		defer close(done)
		worker.Run(ctx)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not stop after the provider response")
	}
	var limited *ProviderError
	if first.JobID <= 0 || first.Attempt != 1 || !errors.As(response, &limited) || limited.Status != 429 || limited.RetryAfter != 2*time.Second {
		t.Fatalf("want a rate limit on the first call, got %+v: %v", first, response)
	}
	state, attempts, deadline := readRetryJob(t, db, first.JobID)
	if state != "processing" || attempts != 1 {
		t.Fatalf("worker saved its result before stopping: %s, %d attempts", state, attempts)
	}
	assertReceiptCount(t, db, 0)
	if want := before.Add(limited.RetryAfter); deadline.Before(want) {
		t.Fatalf("provider deadline was lost: got %s, want at least %s", deadline, want)
	}

	restartedDB := testdb.Connect(t, dsn)
	restartedProvider := NewMockProvider(restartedDB)
	restartedProvider.delay = 0
	if err := restartedProvider.ConfigureScenario("retry-and-reject"); err != nil {
		t.Fatal(err)
	}
	calls := make(chan Message, 3)
	restarted, mux := testServer(t, restartedDB, nil, func(ctx context.Context, msg Message) error {
		var at time.Time
		if err := restartedDB.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&at); err != nil {
			t.Error(err)
			return err
		}
		if at.Before(deadline) {
			t.Errorf("retried at %s before %s", at, deadline)
		}
		calls <- msg
		return restartedProvider.Send(ctx, msg)
	})
	if err := restarted.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	if state, attempts, due := readRetryJob(t, restartedDB, first.JobID); state != "queued" || attempts != 1 || !due.Equal(deadline) {
		t.Fatalf("recovery changed persisted retry: %s, %d attempts, due %s", state, attempts, due)
	}
	runWorker(t, restarted)
	waitForStatus(t, mux, Status{DeliveryID: id, JobCounts: JobCounts{Sent: 1}})
	if len(calls) != 1 {
		t.Fatalf("want one retry, got %d", len(calls))
	}
	first.Attempt = 2
	if got := <-calls; got != first {
		t.Fatalf("retry changed delivery key, content or budget: %+v", got)
	}
	assertReceiptCount(t, restartedDB, 1)
}

func TestRetryResultDoesNotShortenPersistedDeadline(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	worker, msg := reserveSMSForRateLimitTest(t, db)
	var deadline time.Time
	if err := db.QueryRowContext(t.Context(), `UPDATE delivery_jobs SET next_attempt_at=clock_timestamp()+interval '1 minute' WHERE id=$1 RETURNING next_attempt_at`, msg.JobID).Scan(&deadline); err != nil {
		t.Fatal(err)
	}
	provider := NewMockProvider(db)
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockRateLimited }
	var limited *ProviderError
	if err := provider.Send(t.Context(), msg); !errors.As(err, &limited) || limited.Status != 429 {
		t.Fatalf("expected a rate limit response, got %v", err)
	}
	if _, _, due := readRetryJob(t, db, msg.JobID); !due.Equal(deadline) {
		t.Fatalf("provider shortened deadline: got %s, want %s", due, deadline)
	}
	if err := worker.finishAttempt(t.Context(), msg.JobID, "queued", time.Second); err != nil {
		t.Fatal(err)
	}
	if state, attempts, due := readRetryJob(t, db, msg.JobID); state != "queued" || attempts != 1 || !due.Equal(deadline) {
		t.Fatalf("result shortened deadline or changed budget: %s, %d attempts, due %s, want %s", state, attempts, due, deadline)
	}
}

func TestMockRateLimitRequiresDurableDeadline(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, msg := reserveSMSForRateLimitTest(t, db)
	_, _, deadline := readRetryJob(t, db, msg.JobID)
	if _, err := db.ExecContext(t.Context(), `
		CREATE FUNCTION reject_extended_deadline() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'test blocked deadline write'; END;
		$$;
		CREATE TRIGGER reject_extended_deadline BEFORE UPDATE ON delivery_jobs FOR EACH ROW
		WHEN (NEW.status = 'processing' AND NEW.next_attempt_at > OLD.next_attempt_at)
		EXECUTE FUNCTION reject_extended_deadline();`); err != nil {
		t.Fatal(err)
	}
	provider := NewMockProvider(db)
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockRateLimited }
	var unavailable *ProviderError
	if err := provider.Send(t.Context(), msg); !errors.As(err, &unavailable) || unavailable.Status != 503 || !unavailable.Retryable || unavailable.RetryAfter != 0 {
		t.Fatalf("expected a retryable storage error, got %v", err)
	}
	if state, attempts, due := readRetryJob(t, db, msg.JobID); state != "processing" || attempts != 1 || !due.Equal(deadline) {
		t.Fatalf("failed deadline write changed the job: %s, %d attempts, due %s", state, attempts, due)
	}
	assertReceiptCount(t, db, 0)
}

func reserveSMSForRateLimitTest(t *testing.T, db *sql.DB) (*Handler, Message) {
	t.Helper()
	worker, mux := testServer(t, db, reliabilityUsers(), NewMockProvider(db).Send)
	readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	msg, err := worker.nextJob(t.Context(), true, false)
	if err != nil {
		t.Fatal(err)
	}
	msg.Attempt, err = worker.reserveAttempt(t.Context(), msg.JobID)
	if err != nil || msg.Attempt != 1 {
		t.Fatalf("expected the first reserved attempt, got %d (%v)", msg.Attempt, err)
	}
	return worker, msg
}

func readRetryJob(t *testing.T, db *sql.DB, id int64) (string, int, time.Time) {
	t.Helper()
	var state string
	var attempts int
	var due time.Time
	if err := db.QueryRowContext(t.Context(), `SELECT status,attempts,next_attempt_at FROM delivery_jobs WHERE id=$1`, id).Scan(&state, &attempts, &due); err != nil {
		t.Fatal(err)
	}
	return state, attempts, due
}
