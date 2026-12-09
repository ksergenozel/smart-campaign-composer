package delivery

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestShutdownDrainsActiveCallsWithoutTakingNewJobs(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	entered := make(chan string, 4)
	release := make(chan struct{})
	var calls atomic.Int32
	users := reliabilityUsers()
	users[0].EmailConsent = true
	worker, mux := testServer(t, db, users, func(callCtx context.Context, msg Message) error {
		calls.Add(1)
		entered <- msg.Channel
		select {
		case <-release:
		case <-callCtx.Done():
			return callCtx.Err()
		}
		return provider.Send(callCtx, msg)
	})
	id := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }()
	seen := map[string]bool{}
	for range 2 {
		select {
		case channel := <-entered:
			seen[channel] = true
		case <-time.After(4 * time.Second):
			t.Fatal("both channels did not start")
		}
	}
	if !seen["sms"] || !seen["email"] {
		t.Fatalf("expected two active channels, got %v", seen)
	}
	stop()
	queued := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
	close(release)
	select {
	case <-done:
	case <-time.After(6 * time.Second):
		t.Fatal("worker did not drain")
	}
	if got := status(t, mux, id).JobCounts; got != (JobCounts{Sent: 2}) {
		t.Fatalf("shutdown did not finish both active jobs: %+v", got)
	}
	if got := status(t, mux, queued).JobCounts; got != (JobCounts{Queued: 2}) || calls.Load() != 2 {
		t.Fatalf("shutdown took new work: %+v, %d calls", got, calls.Load())
	}
	assertReceiptCount(t, db, 2)
}
