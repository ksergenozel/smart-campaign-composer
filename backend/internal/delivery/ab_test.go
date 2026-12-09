package delivery

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

const abDeliveryBody = `{"preview_id":"istanbul","ab_test":true,"routing":{"direct_languages":["tr","fr"],"remaining":"fallback","fallback_language":"en","include_unknown":false},"drafts":[{"language":"tr","variant":"A","draft":{"sms":"TR A","email_subject":"TR A","email_body":"TR A"}},{"language":"tr","variant":"B","draft":{"sms":"TR B","email_subject":"TR B","email_body":"TR B"}},{"language":"fr","variant":"A","draft":{"sms":"FR A","email_subject":"FR A","email_body":"FR A"}},{"language":"fr","variant":"B","draft":{"sms":"FR B","email_subject":"FR B","email_body":"FR B"}},{"language":"en","variant":"A","draft":{"sms":"EN A","email_subject":"EN A","email_body":"EN A"}},{"language":"en","variant":"B","draft":{"sms":"EN B","email_subject":"EN B","email_body":"EN B"}}]}`

func TestABAssignmentBalancesRecipientsByTargetLanguage(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	var users []fixtureUser
	for _, id := range []string{"direct-tr", "fr-a", "fr-b", "italian", "german", "english", "unknown"} {
		users = append(users, fixtureUser{ID: id, City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: id != "italian"})
	}
	_, mux := testServer(t, db, users, NewMockProvider(db).Send)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET preferred_language=CASE id
		WHEN 'direct-tr' THEN 'tr' WHEN 'fr-a' THEN 'fr' WHEN 'fr-b' THEN 'fr' WHEN 'italian' THEN 'it'
		WHEN 'german' THEN 'de' WHEN 'english' THEN 'en' END`); err != nil {
		t.Fatal(err)
	}
	id := approve(t, mux, abDeliveryBody)
	response := start(mux, id)
	started := readStatus(t, response, 202)
	counts := abCounts(t, response)
	if started.Queued != 11 || counts["A"].Queued+counts["B"].Queued != 11 {
		t.Fatalf("incorrect initial work: %s", response.Body)
	}
	read := request(mux, http.MethodGet, "/api/deliveries/"+started.DeliveryID, "")
	if rest := abCounts(t, read); rest["A"] != counts["A"] || rest["B"] != counts["B"] {
		t.Fatalf("initial A/B counts changed: %s", read.Body)
	}
	rows, err := db.QueryContext(t.Context(), `SELECT recipient_id, variant, body FROM delivery_jobs WHERE delivery_id=$1`, started.DeliveryID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	assignment := map[string]string{}
	for rows.Next() {
		var id, variant, body string
		if err := rows.Scan(&id, &variant, &body); err != nil {
			t.Fatal(err)
		}
		if id == "unknown" || (variant != "A" && variant != "B") || (assignment[id] != "" && assignment[id] != variant) {
			t.Fatalf("incorrect recipient/variant %s/%s", id, variant)
		}
		target := "EN"
		if id == "direct-tr" {
			target = "TR"
		} else if strings.HasPrefix(id, "fr-") {
			target = "FR"
		}
		if body != target+" "+variant {
			t.Fatalf("wrong target/variant content: %q", body)
		}
		assignment[id] = variant
	}
	if err := rows.Err(); err != nil || len(assignment) != 6 {
		t.Fatalf("incorrect assignments %v (%v)", assignment, err)
	}
	for _, group := range [][]string{{"direct-tr"}, {"fr-a", "fr-b"}, {"italian", "german", "english"}, {"direct-tr", "fr-a", "fr-b", "italian", "german", "english"}} {
		balance := 0
		for _, id := range group {
			if assignment[id] == "A" {
				balance++
			} else {
				balance--
			}
		}
		if balance > 1 || balance < -1 {
			t.Fatalf("unbalanced group %v: %v", group, assignment)
		}
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET sms_opt_in=false,email_opt_in=false`); err != nil {
		t.Fatal(err)
	}
	emptyID := approve(t, mux, abDeliveryBody)
	empty := readStatus(t, start(mux, emptyID), 202)
	if got := abCounts(t, request(mux, http.MethodGet, "/api/deliveries/"+empty.DeliveryID, "")); got["A"] != (JobCounts{}) || got["B"] != (JobCounts{}) {
		t.Fatalf("nonempty zero audience: %+v", got)
	}
}

func TestABAssignmentSurvivesRestartAndRetry(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	if err := provider.ConfigureScenario("retry-and-reject"); err != nil {
		t.Fatal(err)
	}
	_, mux := testServer(t, db, []fixtureUser{{ID: "only", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}}, provider.Send)
	id := approve(t, mux, abDeliveryBody)
	due := futureSchedule(t, db)
	var results [2]*httptest.ResponseRecorder
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = schedule(mux, id, due.Format(time.RFC3339)) })
	}
	wg.Wait()
	first := readSchedule(t, results[0], 202, due)
	if other := readSchedule(t, results[1], 202, due); other.DeliveryID != first.DeliveryID {
		t.Fatal("concurrent schedules differed")
	}
	if c := abCounts(t, results[0]); c["A"].Queued+c["B"].Queued != 1 {
		t.Fatalf("expected one assigned job: %+v", c)
	}
	assertScheduleWaiting(t, db, first.DeliveryID, due, 1)
	var jobID int64
	var variant, body string
	if err := db.QueryRowContext(t.Context(), `SELECT id,variant,body FROM delivery_jobs WHERE delivery_id=$1`, first.DeliveryID).Scan(&jobID, &variant, &body); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET preferred_language='fr' WHERE id='only'; UPDATE delivery_jobs SET next_attempt_at=clock_timestamp()`); err != nil {
		t.Fatal(err)
	}
	msg := Message{JobID: jobID, Attempt: 1, Channel: "sms", UserID: "only", Body: body}
	if _, err := db.ExecContext(t.Context(), `UPDATE delivery_jobs SET status='processing',attempts=1 WHERE id=$1`, jobID); err != nil {
		t.Fatal(err)
	}
	if response, ok := provider.Send(t.Context(), msg).(*ProviderError); !ok || response.Status != 429 {
		t.Fatalf("expected SMS 429: %v", response)
	}
	secondDB := testdb.Connect(t, dsn)
	restartedProvider := NewMockProvider(secondDB)
	restartedProvider.variableDelay = false
	restartedProvider.delay = 0
	calls := make(chan Message, 1)
	worker, restarted := testServer(t, secondDB, nil, func(ctx context.Context, m Message) error { calls <- m; return restartedProvider.Send(ctx, m) })
	if err := worker.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	path := "/api/deliveries/" + first.DeliveryID
	if pending := abCounts(t, request(restarted, http.MethodGet, path, "")); pending[variant].Retrying != 1 {
		t.Fatalf("expected pending retry: %+v", pending)
	}
	runWorker(t, worker)
	limit := time.Now().Add(5 * time.Second)
	for {
		current := abCounts(t, request(restarted, http.MethodGet, path, ""))
		if current[variant].Sent == 1 {
			break
		}
		if time.Now().After(limit) {
			t.Fatalf("retry did not finish: %+v", current)
		}
		time.Sleep(20 * time.Millisecond)
	}
	msg.Attempt = 2
	if got := <-calls; got != msg {
		t.Fatalf("retry changed job or content: %+v / %+v", got, msg)
	}
	assertReceiptCount(t, secondDB, 1)
}

func TestABCountsUsePersistedJobStates(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, []fixtureUser{{ID: "one", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}, {ID: "two", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}}, NewMockProvider(db).Send)
	delivery := readStatus(t, start(mux, approve(t, mux, abDeliveryBody)), 202)
	for _, update := range []string{`UPDATE delivery_jobs SET status='failed',attempts=1 WHERE variant='A' AND channel='sms'`, `UPDATE delivery_jobs SET status='uncertain' WHERE variant='A' AND channel='email'`, `UPDATE delivery_jobs SET status='skipped' WHERE variant='B' AND channel='sms'`, `UPDATE delivery_jobs SET status='queued',attempts=1 WHERE variant='B' AND channel='email'`} {
		if _, err := db.ExecContext(t.Context(), update); err != nil {
			t.Fatal(err)
		}
	}
	res := request(mux, http.MethodGet, "/api/deliveries/"+delivery.DeliveryID, "")
	if got := abCounts(t, res); got["A"] != (JobCounts{Failed: 1, Uncertain: 1}) || got["B"] != (JobCounts{Skipped: 1, Retrying: 1}) {
		t.Fatalf("incorrect variant statuses: %s", res.Body)
	}
}

func abCounts(t *testing.T, r *httptest.ResponseRecorder) map[string]JobCounts {
	t.Helper()
	var data struct {
		Counts map[string]JobCounts `json:"variant_counts"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &data); err != nil || len(data.Counts) != 2 {
		t.Fatalf("missing variant counters: %d %s (%v)", r.Code, r.Body, err)
	}
	for _, key := range []string{"A", "B"} {
		if _, ok := data.Counts[key]; !ok {
			t.Fatalf("missing %s counters: %s", key, r.Body)
		}
	}
	return data.Counts
}

func TestABVariantDoesNotBypassDeduplication(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	worker, mux := testServer(t, db, []fixtureUser{{ID: "only", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}}, provider.Send)
	first := readStatus(t, start(mux, approve(t, mux, approvalBody)), 202)
	runWorker(t, worker)
	waitForStatus(t, mux, Status{DeliveryID: first.DeliveryID, JobCounts: JobCounts{Sent: 1}})
	ab := strings.Replace(abDeliveryBody, `"sms":"TR A"`, `"sms":"Approved SMS"`, 1)
	second := readStatus(t, start(mux, approve(t, mux, ab)), 202)
	path := "/api/deliveries/" + second.DeliveryID
	limit := time.Now().Add(5 * time.Second)
	for {
		current := abCounts(t, request(mux, http.MethodGet, path, ""))
		if current["A"].Skipped == 1 {
			break
		}
		if time.Now().After(limit) {
			t.Fatalf("identical content was not skipped: %+v", current)
		}
		time.Sleep(20 * time.Millisecond)
	}
	assertReceiptCount(t, db, 1)
}

func requireNoABDelivery(t *testing.T, db *sql.DB) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM deliveries)+(SELECT count(*) FROM delivery_jobs)`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected work: %d (%v)", count, err)
	}
}

func TestABAssignedPayloadStillValidatedAtStart(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	_, mux := testServer(t, db, []fixtureUser{{ID: "one", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}}, NewMockProvider(db).Send)
	body := strings.Replace(abDeliveryBody, `"sms":"TR A"`, `"sms":"`+strings.Repeat("é", 155)+` {{first_name}}"`, 1)
	id := approve(t, mux, body)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET first_name='Longer' WHERE id='one'`); err != nil {
		t.Fatal(err)
	}
	if r := start(mux, id); r.Code != http.StatusUnprocessableEntity || !strings.Contains(r.Body.String(), "length_limit") {
		t.Fatalf("want 422, got %d %s", r.Code, r.Body)
	}
	requireNoABDelivery(t, db)
}
