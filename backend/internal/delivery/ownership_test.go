package delivery

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestWorkerOwnershipHoldsUntilActiveCallFinishes(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	firstCtx, stopFirst := context.WithCancel(t.Context())
	defer stopFirst()
	entered := make(chan Message, 2)
	release := make(chan struct{})
	defer func() { closeIfOpen(release) }()
	firstProvider := NewMockProvider(db)
	firstProvider.variableDelay = false
	first, mux := testServer(t, db, reliabilityUsers(), func(ctx context.Context, m Message) error {
		entered <- m
		select {
		case <-release:
			return firstProvider.Send(ctx, m)
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	firstID := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
	firstDone := make(chan struct{})
	go func() { defer close(firstDone); first.Run(firstCtx) }()
	select {
	case <-entered:
	case <-time.After(4 * time.Second):
		t.Fatal("first worker did not enter provider")
	}
	stopFirst()
	secondID := readStatus(t, start(mux, approve(t, mux, strings.Replace(approvalBody, "Approved SMS", "Other SMS", 1))), http.StatusAccepted).DeliveryID
	secondDB := testdb.Connect(t, dsn)
	secondProvider := NewMockProvider(secondDB)
	secondProvider.variableDelay = false
	secondCalls := make(chan Message, 4)
	second, _ := testServer(t, secondDB, nil, func(ctx context.Context, m Message) error {
		secondCalls <- m
		return secondProvider.Send(ctx, m)
	})
	if err := second.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := status(t, mux, firstID); got.Processing != 1 {
		t.Fatalf("standby recovery changed processing job: %+v", got)
	}
	runWorker(t, second)
	select {
	case m := <-secondCalls:
		t.Fatalf("standby called provider before owner drained: %+v", m)
	case <-time.After(1400 * time.Millisecond):
	}
	if got := status(t, mux, firstID); got.Processing != 1 {
		t.Fatalf("standby changed processing job: %+v", got)
	}
	close(release)
	select {
	case <-firstDone:
	case <-time.After(4 * time.Second):
		t.Fatal("owner did not drain")
	}
	waitForStatus(t, mux, Status{DeliveryID: firstID, JobCounts: JobCounts{Sent: 1}})
	waitForStatus(t, mux, Status{DeliveryID: secondID, JobCounts: JobCounts{Sent: 1}})
	if len(secondCalls) != 1 || (<-secondCalls).Body != "Other SMS" {
		t.Fatal("standby did not take exactly the remaining job")
	}
}

func TestWorkerTakesOverAfterLockSessionLoss(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	firstCtx, stopFirst := context.WithCancel(t.Context())
	defer stopFirst()
	entered := make(chan Message, 4)
	release := make(chan struct{})
	first, mux := testServer(t, db, reliabilityUsers(), func(ctx context.Context, m Message) error {
		entered <- m
		select {
		case <-release:
			// A late failure must not reopen the new owner's accepted job.
			return context.DeadlineExceeded
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	initial := readStatus(t, start(mux, approve(t, mux, approvalBody)), 202)
	firstDone := make(chan struct{})
	go func() { defer close(firstDone); first.Run(firstCtx) }()
	defer func() { stopFirst(); closeIfOpen(release); <-firstDone }()
	var original Message
	select {
	case original = <-entered:
	case <-time.After(4 * time.Second):
		t.Fatal("owner did not start")
	}
	var disconnected bool
	if err := db.QueryRowContext(t.Context(), `SELECT pg_terminate_backend(pid) FROM pg_locks
		WHERE locktype='advisory' AND granted AND database=(SELECT oid FROM pg_database WHERE datname=current_database())
		AND classid=0 AND objid=$1 AND objsubid=1`, workerLockKey).Scan(&disconnected); err != nil || !disconnected {
		t.Fatalf("could not terminate owner session: %v (%v)", disconnected, err)
	}
	secondDB := testdb.Connect(t, dsn)
	provider := NewMockProvider(secondDB)
	provider.variableDelay = false
	calls := make(chan Message, 3)
	second, _ := testServer(t, secondDB, nil, func(ctx context.Context, m Message) error {
		calls <- m
		return provider.Send(ctx, m)
	})
	runWorker(t, second)
	waitForStatus(t, mux, Status{DeliveryID: initial.DeliveryID, JobCounts: JobCounts{Sent: 1}})
	if len(calls) != 1 {
		t.Fatalf("expected one takeover call, got %d", len(calls))
	}
	original.Attempt++
	if got := <-calls; got != original {
		t.Fatalf("takeover changed job identity or attempt: %+v", got)
	}
	other := readStatus(t, start(mux, approve(t, mux, strings.Replace(approvalBody, "Approved SMS", "Other SMS", 1))), 202)
	waitForStatus(t, mux, Status{DeliveryID: other.DeliveryID, JobCounts: JobCounts{Sent: 1}})
	stopFirst()
	close(release)
	select {
	case <-firstDone:
	case <-time.After(4 * time.Second):
		t.Fatal("old owner did not stop")
	}
	if len(entered) != 0 || status(t, mux, initial.DeliveryID).Sent != 1 {
		t.Fatal("old owner started new work or reopened the completed job")
	}
	assertReceiptCount(t, db, 2)
}

func closeIfOpen(ch chan struct{}) {
	select {
	case <-ch:
	default:
		close(ch)
	}
}
