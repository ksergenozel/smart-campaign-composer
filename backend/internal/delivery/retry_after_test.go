package delivery

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/storage"
	"smart-campaign-composer/backend/internal/testdb"
)

func TestRetryAfterPausesOnlyAffectedChannel(t *testing.T) {
	for _, mode := range []string{"running", "restart", "final attempt"} {
		t.Run(mode, func(t *testing.T) {
			dsn := testdb.New(t)
			db := testdb.Connect(t, dsn)
			provider := NewMockProvider(db)
			provider.variableDelay = false
			provider.delay = 0
			provider.scenario = func(msg Message) mockOutcome {
				if msg.UserID == "buyer" && (msg.Attempt == 1 || mode == "final attempt") {
					return mockRateLimited
				}
				return mockSuccess
			}
			users := append(reliabilityUsers(), fixtureUser{ID: "other", City: "Ankara", SMSConsent: true, EmailConsent: true})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			type providerCall struct {
				Message
				at time.Time
			}
			calls := make(chan providerCall, 4)
			var deadline time.Time
			send := func(ctx context.Context, msg Message) error {
				var at time.Time
				if err := db.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&at); err != nil {
					t.Error(err)
					return err
				}
				err := provider.Send(ctx, msg)
				if msg.UserID == "buyer" && (mode == "final attempt" || msg.Attempt == 1) {
					var limited *ProviderError
					if msg.UserID != "buyer" || msg.Channel != "sms" || !errors.As(err, &limited) || limited.Status != 429 {
						t.Errorf("first call did not return SMS 429: %+v (%v)", msg, err)
					}
					deadline = at.Add(2 * time.Second)
					if mode != "final attempt" {
						_, _, deadline = readRetryJob(t, db, msg.JobID)
					}
					if _, updateErr := db.ExecContext(ctx, `UPDATE delivery_jobs SET next_attempt_at=clock_timestamp() WHERE recipient_id='other' AND channel='sms'`); updateErr != nil {
						t.Error(updateErr)
					}
					if mode == "restart" {
						cancel()
					}
				}
				calls <- providerCall{msg, at}
				return err
			}
			worker, mux := testServer(t, db, users, send)
			first := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
			second := readStatus(t, start(mux, approve(t, mux, strings.Replace(approvalBody, `"istanbul"`, `"ankara"`, 1))), http.StatusAccepted).DeliveryID
			if _, err := db.ExecContext(t.Context(), `UPDATE delivery_jobs SET next_attempt_at=clock_timestamp()+interval '1 minute' WHERE recipient_id='other' AND channel='sms'`); err != nil {
				t.Fatal(err)
			}
			if mode == "final attempt" {
				if _, err := db.ExecContext(t.Context(), `UPDATE delivery_jobs SET attempts=2 WHERE delivery_id=$1`, first); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "restart" {
				worker.Run(ctx)
				worker, mux = testServer(t, testdb.Connect(t, dsn), nil, send)
				if err := worker.Recover(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			runWorker(t, worker)
			if got := waitForFinished(t, mux, second); got.Sent != 2 {
				t.Fatalf("second campaign did not send both channels: %+v", got)
			}
			got := waitForFinished(t, mux, first)
			wantCalls := 4
			if mode == "final attempt" {
				wantCalls = 3
				if got.Failed != 1 {
					t.Fatalf("final attempt did not exhaust the job: %+v", got)
				}
			} else if got.Sent != 1 {
				t.Fatalf("retry did not succeed: %+v", got)
			}
			if len(calls) != wantCalls {
				t.Fatalf("want %d provider calls, got %d", wantCalls, len(calls))
			}
			for range wantCalls {
				call := <-calls
				if call.Channel == "sms" && (call.UserID != "buyer" || call.Attempt == 2) && call.at.Before(deadline) {
					t.Errorf("SMS %s called before channel deadline: %s < %s", call.UserID, call.at, deadline)
				}
				if call.Channel == "email" && !call.at.Before(deadline) {
					t.Errorf("email waited for SMS deadline: %s >= %s", call.at, deadline)
				}
			}
		})
	}
}

func TestRetryAfterSurvivesWorkerStop(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	if err := provider.ConfigureScenario("retry-and-reject"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var first Message
	var before time.Time
	var response error
	// Block the worker result write, not the mock's durable deadline update.
	if _, err := db.ExecContext(t.Context(), `CREATE FUNCTION reject_retry_result() RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN RAISE EXCEPTION 'test blocked worker result write'; END $$;
	CREATE TRIGGER reject_retry_result BEFORE UPDATE ON delivery_jobs FOR EACH ROW
	WHEN (OLD.status = 'processing' AND NEW.status = 'queued') EXECUTE FUNCTION reject_retry_result()`); err != nil {
		t.Fatal(err)
	}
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
	if _, err := restartedDB.ExecContext(t.Context(), `DROP TRIGGER reject_retry_result ON delivery_jobs`); err != nil {
		t.Fatal(err)
	}
	restartedProvider := NewMockProvider(restartedDB)
	restartedProvider.variableDelay = false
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
	provider.variableDelay = false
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
	provider.variableDelay = false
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

func TestMockRateLimitPreservesChannelDeadline(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, msg := reserveSMSForRateLimitTest(t, db)
	var deadline time.Time
	if err := db.QueryRowContext(t.Context(), `INSERT INTO delivery_channel_cooldowns (channel, blocked_until)
		VALUES ('sms', clock_timestamp()+interval '1 minute') RETURNING blocked_until`).Scan(&deadline); err != nil {
		t.Fatal(err)
	}
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockRateLimited }
	var limited *ProviderError
	if err := provider.Send(t.Context(), msg); !errors.As(err, &limited) || limited.Status != 429 {
		t.Fatalf("expected a rate limit response, got %v", err)
	}
	var got time.Time
	if err := db.QueryRowContext(t.Context(), `SELECT blocked_until FROM delivery_channel_cooldowns WHERE channel='sms'`).Scan(&got); err != nil || !got.Equal(deadline) {
		t.Fatalf("channel deadline changed: got %s, want %s (%v)", got, deadline, err)
	}
}

func TestMockRateLimitRollsBackIfChannelWriteFails(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, msg := reserveSMSForRateLimitTest(t, db)
	_, _, deadline := readRetryJob(t, db, msg.JobID)
	if _, err := db.ExecContext(t.Context(), `ALTER TABLE delivery_channel_cooldowns ADD CONSTRAINT reject_sms_cooldown CHECK (channel <> 'sms')`); err != nil {
		t.Fatal(err)
	}
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockRateLimited }
	var unavailable *ProviderError
	if err := provider.Send(t.Context(), msg); !errors.As(err, &unavailable) || unavailable.Status != 503 || !unavailable.Retryable || unavailable.RetryAfter != 0 {
		t.Fatalf("expected retryable storage error, got %v", err)
	}
	if state, attempts, due := readRetryJob(t, db, msg.JobID); state != "processing" || attempts != 1 || !due.Equal(deadline) {
		t.Fatalf("failed channel write changed the job: %s, %d attempts, due %s", state, attempts, due)
	}
	assertReceiptCount(t, db, 0)
}

func TestNon429OutcomesLeaveChannelOpen(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, msg := reserveSMSForRateLimitTest(t, db)
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockTemporaryFailure }
	var unavailable *ProviderError
	if err := provider.Send(t.Context(), msg); !errors.As(err, &unavailable) || unavailable.Status != 503 {
		t.Fatalf("expected temporary failure, got %v", err)
	}
	provider.scenario = nil
	if err := provider.Send(t.Context(), msg); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM delivery_channel_cooldowns`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("non-429 response created a cooldown: %d (%v)", count, err)
	}
}

func TestChannelCooldownMigrationPreservesQueue(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if _, err := db.ExecContext(t.Context(), `DROP TABLE delivery_channel_cooldowns; DELETE FROM schema_migrations WHERE version=13;`); err != nil {
		t.Fatal(err)
	}
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	worker, mux := testServer(t, db, reliabilityUsers(), provider.Send)
	readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	var msg Message
	if err := db.QueryRowContext(t.Context(), `SELECT id, recipient_id, channel, subject, body FROM delivery_jobs`).Scan(&msg.JobID, &msg.UserID, &msg.Channel, &msg.Subject, &msg.Body); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE delivery_jobs SET status='processing', attempts=1 WHERE id=$1`, msg.JobID); err != nil {
		t.Fatal(err)
	}
	msg.Attempt = 1
	if err := provider.Send(t.Context(), msg); err != nil {
		t.Fatal(err)
	}
	_, _, deadline := readRetryJob(t, db, msg.JobID)
	for range 2 {
		if err := storage.Migrate(t.Context(), db); err != nil {
			t.Fatal(err)
		}
	}
	if state, attempts, due := readRetryJob(t, db, msg.JobID); state != "processing" || attempts != 1 || !due.Equal(deadline) {
		t.Fatalf("upgrade changed the existing job: %s, %d attempts, due %s", state, attempts, due)
	}
	if err := worker.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	if state, _, _ := readRetryJob(t, db, msg.JobID); state != "sent" {
		t.Fatalf("upgrade lost the accepted state: %s", state)
	}
	assertReceiptCount(t, db, 1)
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
