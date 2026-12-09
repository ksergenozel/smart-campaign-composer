package delivery

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestWorkerRechecksQueuedChannelEligibility(t *testing.T) {
	for _, tc := range []struct {
		name, change, sentChannel string
	}{
		{"opt out", `UPDATE users SET sms_opt_in=false WHERE id='buyer'`, "email"},
		{"missing phone", `UPDATE users SET phone=NULL WHERE id='buyer'`, "email"},
		{"blank email", `UPDATE users SET email='  ' WHERE id='buyer'`, "sms"},
		{"deleted recipient", `DELETE FROM events WHERE user_id='buyer'; DELETE FROM users WHERE id='buyer'`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testdb.Connect(t, testdb.New(t))
			provider := NewMockProvider(db)
			provider.variableDelay = false
			provider.delay = 0
			var calls atomic.Int32
			worker, mux := testServer(t, db, []fixtureUser{
				{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true},
			}, func(ctx context.Context, msg Message) error {
				calls.Add(1)
				if msg.Channel != tc.sentChannel {
					t.Errorf("ineligible %s reached the provider", msg.Channel)
				}
				return provider.Send(ctx, msg)
			})
			initial := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
			if initial.Queued != 2 {
				t.Fatalf("want two initial jobs, got %+v", initial)
			}
			if _, err := db.ExecContext(t.Context(), tc.change); err != nil {
				t.Fatal(err)
			}
			runWorker(t, worker)
			want := map[string]channelMetrics{}
			sent := 0
			for _, channel := range []string{"sms", "email"} {
				want[channel] = channelMetrics{JobCounts: JobCounts{Skipped: 1}}
				if channel == tc.sentChannel {
					want[channel] = channelMetrics{JobCounts: JobCounts{Sent: 1}, ReservedAttempts: 1}
					sent++
				}
			}
			if got := waitForFinished(t, mux, initial.DeliveryID).JobCounts; got != (JobCounts{Sent: sent, Skipped: 2 - sent}) {
				t.Fatalf("unexpected terminal counts: %+v", got)
			}
			assertConsentMetrics(t, mux, want["sms"], want["email"])
			assertReceiptCount(t, db, sent)
			if calls.Load() != int32(sent) {
				t.Fatalf("want %d provider calls, got %d", sent, calls.Load())
			}
		})
	}
}

func TestWorkerRechecksConsentBeforeRetry(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	provider.scenario = func(msg Message) mockOutcome {
		if msg.Channel == "sms" && msg.Attempt == 1 {
			return mockRateLimited
		}
		return mockSuccess
	}
	enteredEmail, releaseEmail := make(chan struct{}), make(chan struct{})
	var smsCalls atomic.Int32
	worker, mux := testServer(t, db, []fixtureUser{
		{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true},
	}, func(ctx context.Context, msg Message) error {
		if msg.Channel == "sms" {
			smsCalls.Add(1)
		} else {
			close(enteredEmail)
			select {
			case <-releaseEmail:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return provider.Send(ctx, msg)
	})
	approval := approve(t, mux, approvalBody)
	id := readStatus(t, start(mux, approval), http.StatusAccepted).DeliveryID
	runWorker(t, worker)
	select {
	case <-enteredEmail:
	case <-time.After(5 * time.Second):
		t.Fatal("email did not start while SMS was waiting for retry")
	}
	waitForStatus(t, mux, Status{DeliveryID: id, JobCounts: JobCounts{Processing: 1, Retrying: 1}})
	setBuyerSMSConsent(t, db, false)
	close(releaseEmail)
	want := Status{DeliveryID: id, JobCounts: JobCounts{Sent: 1, Skipped: 1}}
	if got := waitForFinished(t, mux, id); got != want {
		t.Fatalf("want %+v, got %+v", want, got)
	}
	if smsCalls.Load() != 1 {
		t.Fatalf("want one SMS provider call, got %d", smsCalls.Load())
	}
	assertConsentMetrics(t, mux,
		channelMetrics{JobCounts: JobCounts{Skipped: 1}, ReservedAttempts: 1},
		channelMetrics{JobCounts: JobCounts{Sent: 1}, ReservedAttempts: 1})
	assertReceiptCount(t, db, 1)
	setBuyerSMSConsent(t, db, true)
	if got := readStatus(t, start(mux, approval), http.StatusAccepted); got != want {
		t.Fatalf("restored consent reopened the skipped job: %+v", got)
	}
}

func TestWorkerKeepsAcceptedDeliveryAfterConsentRevocation(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockLostResponse }
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	worker, mux := testServer(t, db, reliabilityUsers(), func(ctx context.Context, msg Message) error {
		err := provider.Send(ctx, msg)
		cancel()
		result <- err
		return err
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
	if len(result) != 1 {
		t.Fatal("provider was not called")
	}
	if err := <-result; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected the provider to lose its response after acceptance, got %v", err)
	}
	setBuyerSMSConsent(t, db, false)
	restarted, mux := testServer(t, db, nil, func(ctx context.Context, msg Message) error {
		t.Error("accepted job reached the provider again")
		return provider.Send(ctx, msg)
	})
	if err := restarted.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	runWorker(t, restarted)
	waitForStatus(t, mux, Status{DeliveryID: id, JobCounts: JobCounts{Sent: 1}})
	assertConsentMetrics(t, mux, channelMetrics{JobCounts: JobCounts{Sent: 1}, ReservedAttempts: 1}, channelMetrics{})
	assertReceiptCount(t, db, 1)
}

func setBuyerSMSConsent(t *testing.T, db *sql.DB, allowed bool) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET sms_opt_in=$1 WHERE id='buyer'`, allowed); err != nil {
		t.Fatal(err)
	}
}

func assertConsentMetrics(t *testing.T, mux http.Handler, sms, email channelMetrics) {
	t.Helper()
	r := request(mux, http.MethodGet, "/api/metrics", "")
	var got map[string]channelMetrics
	if r.Code != http.StatusOK || json.Unmarshal(r.Body.Bytes(), &got) != nil || len(got) != 2 || got["sms"] != sms || got["email"] != email {
		t.Fatalf("unexpected consent metrics: %d %s", r.Code, r.Body)
	}
}
