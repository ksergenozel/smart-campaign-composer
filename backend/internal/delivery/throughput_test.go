package delivery

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestParallelCallsPreserveDedupAndDrainBeforeRecovery(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	entered := make(chan Message, 8)
	release := make(chan struct{})
	worker, mux := testServer(t, db, reliabilityUsers(), func(ctx context.Context, msg Message) error {
		entered <- msg
		if msg.Body == "Approved SMS" {
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		} else if msg.Attempt == 1 {
			// Fail this job's result write, while the first job is still active.
			return errors.New("force terminal write probe")
		}
		return provider.Send(ctx, msg)
	})
	if _, err := db.ExecContext(t.Context(), `CREATE FUNCTION reject_probe() RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN RAISE EXCEPTION 'probe result write blocked'; END $$;
	CREATE TRIGGER reject_probe BEFORE UPDATE ON delivery_jobs FOR EACH ROW
	WHEN (NEW.status = 'failed' AND OLD.attempts = 1 AND OLD.body = 'Recovery probe') EXECUTE FUNCTION reject_probe()`); err != nil {
		t.Fatal(err)
	}
	first := readStatus(t, start(mux, approve(t, mux, approvalBody)), 202).DeliveryID
	duplicate := readStatus(t, start(mux, approve(t, mux, approvalBody)), 202).DeliveryID
	probe := readStatus(t, start(mux, approve(t, mux, strings.Replace(approvalBody, "Approved SMS", "Recovery probe", 1))), 202).DeliveryID
	runWorker(t, worker)
	for _, want := range []string{"Approved SMS", "Recovery probe"} {
		select {
		case got := <-entered:
			if got.Body != want {
				t.Fatalf("want %s in flight, got %+v", want, got)
			}
		case <-time.After(4 * time.Second):
			t.Fatalf("provider did not start %s", want)
		}
	}
	select {
	case got := <-entered:
		t.Fatalf("live job was repeated during recovery: %+v", got)
	case <-time.After(1200 * time.Millisecond):
	}
	if got := status(t, mux, first); got.Processing != 1 {
		t.Fatalf("active job was recovered early: %+v", got)
	}
	close(release)
	waitForStatus(t, mux, Status{DeliveryID: first, JobCounts: JobCounts{Sent: 1}})
	waitForStatus(t, mux, Status{DeliveryID: duplicate, JobCounts: JobCounts{Skipped: 1}})
	waitForStatus(t, mux, Status{DeliveryID: probe, JobCounts: JobCounts{Sent: 1}})
	assertReceiptCount(t, db, 2)
}

func TestDeliveryLoadPreservesChannelLimits(t *testing.T) {
	t.Run("fixed delay", func(t *testing.T) { checkDeliveryLoad(t, false) })
	t.Run("default delay", func(t *testing.T) { checkDeliveryLoad(t, true) })
}

func checkDeliveryLoad(t *testing.T, useDefaultDelay bool) {
	t.Helper()
	const count = 1000
	db := testdb.Connect(t, testdb.New(t))
	users := make([]fixtureUser, count)
	for i := range users {
		users[i] = fixtureUser{ID: fmt.Sprintf("load-%d", i), City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}
	}
	provider := NewMockProvider(db)
	if !useDefaultDelay {
		provider.variableDelay = false
		provider.delay = 50 * time.Millisecond
	}
	var mu sync.Mutex
	starts := map[string][]time.Time{}
	active, peak := map[string]int{}, map[string]int{}
	worker, mux := testServer(t, db, users, func(ctx context.Context, msg Message) error {
		mu.Lock()
		starts[msg.Channel] = append(starts[msg.Channel], time.Now())
		active[msg.Channel]++
		peak[msg.Channel] = max(peak[msg.Channel], active[msg.Channel])
		mu.Unlock()
		defer func() {
			mu.Lock()
			active[msg.Channel]--
			mu.Unlock()
		}()
		return provider.Send(ctx, msg)
	})
	approvalID := approve(t, mux, approvalBody)
	began := time.Now()
	id := readStatus(t, start(mux, approvalID), http.StatusAccepted).DeliveryID
	// This is a hang guard, not a throughput target. The separate Compose benchmark measures speed.
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }()
	defer func() { cancel(); <-done }()
	for status(t, mux, id).Sent != 2*count {
		if wait(ctx, 50*time.Millisecond) != nil {
			t.Fatalf("2,000 jobs did not finish before the deadline: %+v", status(t, mux, id).JobCounts)
		}
	}
	elapsed := time.Since(began)
	mu.Lock()
	defer mu.Unlock()
	for _, ch := range []string{"sms", "email"} {
		times := starts[ch]
		if len(times) != count || peak[ch] > 32 || peak[ch] < 2 {
			t.Fatalf("%s: %d starts, %d concurrent", ch, len(times), peak[ch])
		}
		slices.SortFunc(times, time.Time.Compare)
		maxWindow, left := 0, 0
		for right, at := range times {
			for at.Sub(times[left]) >= time.Second {
				left++
			}
			maxWindow = max(maxWindow, right-left+1)
		}
		if maxWindow > 100 {
			t.Fatalf("%s: %d starts in a sliding second", ch, maxWindow)
		}
		rate := float64(count-1) / times[len(times)-1].Sub(times[0]).Seconds()
		var span float64
		if err := db.QueryRowContext(t.Context(), `SELECT EXTRACT(EPOCH FROM (max(r.accepted_at) - $2::timestamptz))
			FROM provider_receipts r JOIN delivery_jobs j ON j.id=r.job_id WHERE j.channel=$1`, ch, times[0]).Scan(&span); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %.2f starts/s, %.2f accepts/s from first call, max window %d, peak concurrent %d; end to end %s", ch, rate, count/span, maxWindow, peak[ch], elapsed.Round(time.Millisecond))
	}
	assertReceiptCount(t, db, 2*count)
	var unexpected int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM delivery_jobs WHERE delivery_id=$1 AND (attempts<>1 OR status<>'sent')`, id).Scan(&unexpected); err != nil || unexpected != 0 {
		t.Fatalf("expected one attempt per sent job, got %d unexpected jobs (%v)", unexpected, err)
	}
}
