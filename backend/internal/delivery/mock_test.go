package delivery

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestRandomMockScenarioIsRepeatableAndBounded(t *testing.T) {
	type call struct {
		jobID           int64
		attempt, status int
	}
	want := []call{
		{4, 1, 503}, {17, 1, 429}, {1925, 1, 429},
		{4, 2, 200}, {17, 2, 503}, {1925, 2, 429},
		{17, 3, 200}, {1925, 3, 503},
	}
	for _, name := range []string{"first", "repeated"} {
		t.Run(name, func(t *testing.T) {
			db := testdb.Connect(t, testdb.New(t))
			provider := NewMockProvider(db)
			if err := provider.ConfigureScenario("random"); err != nil {
				t.Fatal(err)
			}
			users := []fixtureUser{
				{ID: "a", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
				{ID: "b", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
				{ID: "c", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
			}
			calls := make(chan call, 9)
			worker, mux := testServer(t, db, users, func(ctx context.Context, msg Message) error {
				err := provider.Send(ctx, msg)
				status := 200
				var pe *ProviderError
				if errors.As(err, &pe) {
					status = pe.Status
				} else if err != nil {
					status = 0
				}
				calls <- call{msg.JobID, msg.Attempt, status}
				return err
			})
			id := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
			if _, err := db.ExecContext(t.Context(), `WITH jobs AS (
				DELETE FROM delivery_jobs WHERE delivery_id=$1 RETURNING id,delivery_id,recipient_id,channel,subject,body,next_attempt_at,variant
			)
			INSERT INTO delivery_jobs (id,delivery_id,recipient_id,channel,subject,body,next_attempt_at,variant) OVERRIDING SYSTEM VALUE
			SELECT CASE id WHEN 1 THEN 4 WHEN 2 THEN 17 WHEN 3 THEN 1925 END,delivery_id,recipient_id,channel,subject,body,next_attempt_at,variant FROM jobs`, id); err != nil {
				t.Fatal(err)
			}
			runWorker(t, worker)
			if got := waitForFinished(t, mux, id); got.JobCounts != (JobCounts{Sent: 2, Failed: 1}) {
				t.Fatalf("unexpected final delivery status: %+v", got)
			}
			var got []call
			for len(calls) > 0 {
				got = append(got, <-calls)
			}
			// Backoff and response times can interleave jobs; each job's result must stay fixed.
			for _, expected := range want {
				if !slices.Contains(got, expected) {
					t.Fatalf("missing %+v: %+v", expected, got)
				}
			}
			if len(got) != len(want) {
				t.Fatalf("unexpected attempt count: %+v", got)
			}
			assertReceiptCount(t, db, 2)
		})
	}
}

func TestRandomMockResultsUseStableVariation(t *testing.T) {
	outcomes := make(map[mockOutcome]int)
	delays := make(map[time.Duration]bool)
	for job := int64(1); job <= 1000; job++ {
		message := Message{JobID: job, Attempt: 1}
		delay, outcome := randomMockResult(message)
		if again, result := randomMockResult(message); again != delay || result != outcome {
			t.Fatal("result changed for the same attempt")
		}
		if delay < 200*time.Millisecond || delay > 900*time.Millisecond {
			t.Fatalf("delay outside documented range: %s", delay)
		}
		delays[delay] = true
		outcomes[outcome]++
	}
	if len(delays) < 2 || outcomes[mockTemporaryFailure] < 30 || outcomes[mockTemporaryFailure] > 70 ||
		outcomes[mockRateLimited] < 30 || outcomes[mockRateLimited] > 70 || len(outcomes) != 3 {
		t.Fatalf("unexpected variation: %d delays, outcomes %+v", len(delays), outcomes)
	}
}

func TestDefaultMockDistribution(t *testing.T) {
	for _, mode := range []string{"", "none"} {
		t.Run(mode, func(t *testing.T) {
			provider := NewMockProvider(nil)
			if err := provider.ConfigureScenario(mode); err != nil {
				t.Fatal(err)
			}
			outcomes := make(map[mockOutcome]int)
			for id := int64(1); id <= 1000; id++ {
				msg := Message{JobID: id, Attempt: 1}
				delay, outcome := provider.result(msg)
				if again, result := provider.result(msg); again != delay || result != outcome || delay < 50*time.Millisecond || delay > 300*time.Millisecond {
					t.Fatalf("unstable or out-of-range result for %d: %v, %v", id, delay, outcome)
				}
				outcomes[outcome]++
			}
			if mode == "none" {
				if outcomes[mockSuccess] != 1000 {
					t.Fatalf("none simulated failures: %v", outcomes)
				}
			} else if failures, limited := outcomes[mockTemporaryFailure], outcomes[mockRateLimited]; failures < 20 || failures > 40 || limited < 5 || limited > 20 || len(outcomes) != 3 {
				t.Fatalf("unexpected default distribution: %v", outcomes)
			}
		})
	}
}

func TestMockDeliveryScenario(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		if err := NewMockProvider(nil).ConfigureScenario("unknown"); err == nil || !strings.Contains(err.Error(), "none") {
			t.Fatalf("expected unknown scenario error listing none, got %v", err)
		}
	})

	for _, scenario := range []struct {
		name, setting string
		counts        JobCounts
		smsAttempts   int
	}{
		{"none", "none", JobCounts{Sent: 2}, 1},
		{"retry and reject", "retry-and-reject", JobCounts{Sent: 1, Failed: 1}, 2},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			db := testdb.Connect(t, testdb.New(t))
			provider := NewMockProvider(db)
			if err := provider.ConfigureScenario(scenario.setting); err != nil {
				t.Fatal(err)
			}
			type call struct {
				message Message
				err     error
			}
			calls := make(chan call, 6)
			worker, mux := testServer(t, db, []fixtureUser{
				{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true},
			}, func(ctx context.Context, msg Message) error {
				err := provider.Send(ctx, msg)
				calls <- call{msg, err}
				return err
			})
			id := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
			runWorker(t, worker)
			if scenario.setting == "retry-and-reject" {
				waitForStatus(t, mux, Status{DeliveryID: id, JobCounts: JobCounts{Failed: 1, Retrying: 1}})
			}
			if got := waitForFinished(t, mux, id); got.JobCounts != scenario.counts {
				t.Fatalf("want %+v, got %+v", scenario.counts, got.JobCounts)
			}
			assertReceiptCount(t, db, scenario.counts.Sent)
			counts := map[string]int{}
			var smsJobID int64
			for len(calls) > 0 {
				got := <-calls
				channel := got.message.Channel
				counts[channel]++
				if got.message.Attempt != counts[channel] {
					t.Fatalf("%s call %d has attempt %d", channel, counts[channel], got.message.Attempt)
				}
				if channel == "sms" {
					if smsJobID == 0 {
						smsJobID = got.message.JobID
					} else if got.message.JobID != smsJobID {
						t.Fatal("retry changed the delivery key")
					}
				}
				var want ProviderError
				if scenario.setting == "retry-and-reject" {
					switch {
					case channel == "email":
						want = ProviderError{Status: 400}
					case got.message.Attempt == 1:
						want = ProviderError{Status: 429, Retryable: true, RetryAfter: 2 * time.Second}
					}
				}
				var providerErr *ProviderError
				if want.Status == 0 && got.err != nil || want.Status != 0 && (!errors.As(got.err, &providerErr) || *providerErr != want) {
					t.Fatalf("%s call %d: want %+v, got %v", channel, counts[channel], want, got.err)
				}
			}
			if counts["sms"] != scenario.smsAttempts || counts["email"] != 1 {
				t.Fatalf("unexpected attempt counts: %+v", counts)
			}
		})
	}
}
