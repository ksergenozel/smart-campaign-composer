package delivery

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/storage"
	"smart-campaign-composer/backend/internal/testdb"
)

func TestAcceptedContentIsSkippedAcrossApprovals(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.delay = 0
	worker, mux := testServer(db, []audience.User{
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
		if got := waitForFinished(t, mux, third.DeliveryID); got != (Status{DeliveryID: third.DeliveryID, Sent: 1, Skipped: 1}) {
			t.Fatalf("changed content must be delivered: %+v", got)
		}
	}
	assertReceiptCount(t, db, 5)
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
	worker, mux := testServer(db, []audience.User{
		{ID: "buyer", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
	}, NewMockProvider(db).Send)
	if got := readStatus(t, start(mux, "old-approval"), http.StatusAccepted); got != (Status{DeliveryID: "old-delivery", Sent: 1}) {
		t.Fatalf("migration lost existing delivery: %+v", got)
	}
	second := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: second.DeliveryID, Skipped: 1})
	assertReceiptCount(t, db, 0)
}

func TestProviderAcceptanceIsIdempotent(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	provider := NewMockProvider(db)
	provider.delay = 0
	provider.scenario = func(Message) mockOutcome { return mockLostResponse }
	_, mux := testServer(db, []audience.User{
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
	restarted := NewMockProvider(testdb.Connect(t, dsn))
	restarted.delay = 0
	if err := restarted.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}
	assertReceiptCount(t, db, 1)
}

func waitForFinished(t *testing.T, mux http.Handler, id string) Status {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for {
		got := status(t, mux, id)
		if got.Queued == 0 {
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
