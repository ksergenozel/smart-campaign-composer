package delivery

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"smart-campaign-composer/backend/internal/storage"
	"smart-campaign-composer/backend/internal/testdb"
)

func TestLostProviderResponseUsesStatusWithoutResending(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.scenario = func(Message) mockOutcome { return mockLostResponse }
	var calls, lookups atomic.Int32
	worker, mux := testServer(t, db, reliabilityUsers(), nil)
	worker.provider = testProvider{
		send: func(ctx context.Context, m Message) error {
			calls.Add(1)
			return provider.Send(ctx, m)
		},
		status: func(ctx context.Context, id int64) (bool, error) {
			lookups.Add(1)
			return provider.Status(ctx, id)
		},
	}
	id := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: id, JobCounts: JobCounts{Sent: 1}})
	if calls.Load() != 1 || lookups.Load() != 1 {
		t.Fatalf("wanted one send and one status lookup, got %d and %d", calls.Load(), lookups.Load())
	}
	assertReceiptCount(t, db, 1)
}

func TestFinalAmbiguousCallWithUnavailableStatusStaysUncertain(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	var calls atomic.Int32
	worker, mux := testServer(t, db, reliabilityUsers(), nil)
	worker.provider = testProvider{
		send: func(context.Context, Message) error { calls.Add(1); return context.DeadlineExceeded },
		status: func(context.Context, int64) (bool, error) {
			if calls.Load() != 0 {
				return false, errors.New("provider status unavailable")
			}
			return false, nil
		},
	}
	id := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
	if _, err := db.ExecContext(t.Context(), `UPDATE delivery_jobs SET attempts=2 WHERE delivery_id=$1`, id); err != nil {
		t.Fatal(err)
	}
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: id, JobCounts: JobCounts{Uncertain: 1}})
	if calls.Load() != 1 {
		t.Fatalf("expected one remaining call, got %d", calls.Load())
	}
	assertReceiptCount(t, db, 0)
}

func TestCooldownWriteFailureHoldsOnlyAffectedChannel(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if _, err := db.ExecContext(t.Context(), `ALTER TABLE delivery_channel_cooldowns ADD CONSTRAINT reject_sms CHECK (channel <> 'sms')`); err != nil {
		t.Fatal(err)
	}
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.scenario = func(m Message) mockOutcome {
		if m.Channel == "sms" && m.UserID == "buyer" && m.Attempt == 1 {
			return mockRateLimited
		}
		return mockSuccess
	}
	var smsCalls atomic.Int32
	users := append(reliabilityUsers(), fixtureUser{ID: "second", City: "Ankara", SMSConsent: true, EmailConsent: true})
	worker, mux := testServer(t, db, users, func(ctx context.Context, m Message) error {
		if m.Channel == "sms" {
			smsCalls.Add(1)
		}
		return provider.Send(ctx, m)
	})
	first := readStatus(t, start(mux, approve(t, mux, approvalBody)), 202).DeliveryID
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: first, JobCounts: JobCounts{Processing: 1}})
	second := readStatus(t, start(mux, approve(t, mux, strings.Replace(approvalBody, `"istanbul"`, `"ankara"`, 1))), 202).DeliveryID
	waitForStatus(t, mux, Status{DeliveryID: second, JobCounts: JobCounts{Queued: 1, Sent: 1}})
	if smsCalls.Load() != 1 {
		t.Fatalf("more SMS started while cooldown write failed: %d", smsCalls.Load())
	}
	if _, err := db.ExecContext(t.Context(), `ALTER TABLE delivery_channel_cooldowns DROP CONSTRAINT reject_sms`); err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, mux, Status{DeliveryID: second, JobCounts: JobCounts{Sent: 2}})
	waitForStatus(t, mux, Status{DeliveryID: first, JobCounts: JobCounts{Sent: 1}})
}

func TestMockAcceptanceMigrationCopiesExistingReceipts(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	worker, msg := reserveSMSForRateLimitTest(t, db)
	if _, err := db.ExecContext(t.Context(), `DROP TABLE mock_provider_acceptances; DELETE FROM schema_migrations WHERE version=14;`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `INSERT INTO provider_receipts (job_id) VALUES ($1)`, msg.JobID); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := storage.Migrate(t.Context(), db); err != nil {
			t.Fatal(err)
		}
	}
	if accepted, err := NewMockProvider(db).Status(t.Context(), msg.JobID); !accepted || err != nil {
		t.Fatalf("prior receipt was not imported: %v (%v)", accepted, err)
	}
	if err := worker.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	if state, attempts, _ := readRetryJob(t, db, msg.JobID); state != "sent" || attempts != 1 {
		t.Fatalf("recovery lost prior result: %s, %d attempts", state, attempts)
	}
	assertReceiptCount(t, db, 1)
}
