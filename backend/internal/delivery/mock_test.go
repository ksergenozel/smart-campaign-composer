package delivery

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestMockDeliveryScenario(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		if err := NewMockProvider(nil).ConfigureScenario("unknown"); err == nil {
			t.Fatal("unknown scenario was accepted")
		}
	})

	for _, scenario := range []struct {
		name, setting string
		counts        JobCounts
		smsAttempts   int
	}{
		{"default", "", JobCounts{Sent: 2}, 1},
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
			if scenario.setting != "" {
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
				if scenario.setting != "" {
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
