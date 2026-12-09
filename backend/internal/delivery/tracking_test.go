package delivery

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestHealthAndDeliveryExposeStalledChannel(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	h, mux := testServer(t, db, reliabilityUsers(), MockSend)
	id := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted).DeliveryID
	for _, stale := range []bool{true, false} {
		now := time.Now()
		h.smsHeartbeat.Store(now.UnixNano())
		if stale {
			now = now.Add(-11 * time.Second)
		}
		h.emailHeartbeat.Store(now.UnixNano())
		wantStatus, wantBody := http.StatusOK, `{"status":"ok"}`
		if stale {
			wantStatus, wantBody = http.StatusServiceUnavailable, `{"status":"worker_stalled"}`
		}
		if r := request(mux, http.MethodGet, "/api/health", ""); r.Code != wantStatus || strings.TrimSpace(r.Body.String()) != wantBody {
			t.Errorf("stale=%t: health got %d %s", stale, r.Code, r.Body)
		}
		r := request(mux, http.MethodGet, "/api/deliveries/"+id, "")
		var status struct {
			Stalled *bool `json:"worker_stalled"`
		}
		if err := json.Unmarshal(r.Body.Bytes(), &status); err != nil || r.Code != http.StatusOK || status.Stalled == nil || *status.Stalled != stale {
			t.Errorf("stale=%t: delivery got %d %s (%v)", stale, r.Code, r.Body, err)
		}
	}
}

func TestIdleWorkerRefreshesBothHeartbeats(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	h, _ := testServer(t, db, nil, MockSend)
	h.smsHeartbeat.Store(1)
	h.emailHeartbeat.Store(1)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); h.Run(ctx) }()
	defer func() { cancel(); <-done }()
	sms, email := int64(1), int64(1)
	for _, timeout := range []time.Duration{500 * time.Millisecond, 2 * time.Second} {
		deadline := time.Now().Add(timeout)
		for h.smsHeartbeat.Load() <= sms || h.emailHeartbeat.Load() <= email {
			if time.Now().After(deadline) {
				t.Fatal("idle worker did not refresh both heartbeats")
			}
			time.Sleep(10 * time.Millisecond)
		}
		sms, email = h.smsHeartbeat.Load(), h.emailHeartbeat.Load()
	}
}

func TestHealthTracksDatabaseAvailability(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	h, mux := testServer(t, db, nil, MockSend)
	now := time.Now().UnixNano()
	h.smsHeartbeat.Store(now)
	h.emailHeartbeat.Store(now)
	r := request(mux, http.MethodGet, "/api/health", "")
	if r.Code != 200 || strings.TrimSpace(r.Body.String()) != `{"status":"ok"}` || r.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("healthy response: %d %s", r.Code, r.Body)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/health", "/api/metrics"} {
		start := time.Now()
		r := request(mux, http.MethodGet, path, "")
		if r.Code != 503 || strings.TrimSpace(r.Body.String()) != `{"status":"unavailable"}` || time.Since(start) > 2*time.Second || r.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unavailable %s response: %d %s", path, r.Code, r.Body)
		}
	}
}

func TestMetricsCountPersistedJobs(t *testing.T) {
	dsn := testdb.New(t)
	db := testdb.Connect(t, dsn)
	_, mux := testServer(t, db, nil, MockSend)
	empty := map[string]int{"queued": 0, "processing": 0, "retrying": 0, "sent": 0, "failed": 0, "uncertain": 0, "skipped": 0, "reserved_attempts": 0}
	assertMetrics := func(mux http.Handler, sms, email map[string]int) {
		t.Helper()
		r := request(mux, http.MethodGet, "/api/metrics", "")
		var got map[string]map[string]int
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &got) != nil || r.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("bad metrics: %d %s", r.Code, r.Body)
		}
		if !reflect.DeepEqual(got, map[string]map[string]int{"sms": sms, "email": email}) {
			t.Fatalf("unexpected metrics: %+v", got)
		}
	}
	assertMetrics(mux, empty, empty)
	id := readStatus(t, start(mux, approve(t, mux, approvalBody)), 202).DeliveryID
	for _, j := range []struct {
		id, channel, state string
		attempts           int
	}{
		{"initial", "sms", "queued", 0}, {"retry-past-due", "sms", "queued", 1},
		{"sending", "sms", "processing", 1}, {"accepted", "sms", "sent", 2},
		{"rejected", "sms", "failed", 3}, {"legacy", "sms", "uncertain", 0},
		{"duplicate", "sms", "skipped", 0}, {"email-accepted", "email", "sent", 1},
	} {
		if _, err := db.ExecContext(t.Context(), `INSERT INTO delivery_jobs (delivery_id,recipient_id,channel,status,attempts,body,next_attempt_at) VALUES ($1,$2,$3,$4,$5,'private message', now() - interval '1 minute')`, id, j.id, j.channel, j.state, j.attempts); err != nil {
			t.Fatal(err)
		}
	}
	sms := map[string]int{"queued": 1, "processing": 1, "retrying": 1, "sent": 1, "failed": 1, "uncertain": 1, "skipped": 1, "reserved_attempts": 7}
	email := map[string]int{"queued": 0, "processing": 0, "retrying": 0, "sent": 1, "failed": 0, "uncertain": 0, "skipped": 0, "reserved_attempts": 1}
	assertMetrics(mux, sms, email)
	_, restarted := testServer(t, testdb.Connect(t, dsn), nil, MockSend)
	assertMetrics(restarted, sms, email)
	r := request(restarted, http.MethodGet, "/api/deliveries/"+id, "")
	var got map[string]any
	if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &got) != nil || got["delivery_id"] != id {
		t.Fatalf("bad delivery status: %d %s", r.Code, r.Body)
	}
	for field, count := range sms {
		if field != "reserved_attempts" && got[field] != float64(count+email[field]) {
			t.Fatalf("status disagrees with metrics for %s: %s", field, r.Body)
		}
	}
}

func TestTrackingShowsRetryThenTerminalOutcomes(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	entered, release := make(chan struct{}), make(chan struct{})
	var attempted bool
	provider.scenario = func(m Message) mockOutcome {
		if m.Channel == "email" {
			return mockRejected
		}
		if !attempted {
			attempted = true
			return mockRateLimited
		}
		return mockSuccess
	}
	worker, mux := testServer(t, db, []fixtureUser{{ID: "both", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}}, func(ctx context.Context, m Message) error {
		if m.Channel == "sms" && !attempted {
			close(entered)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return provider.Send(ctx, m)
	})
	id := readStatus(t, start(mux, approve(t, mux, approvalBody)), 202).DeliveryID
	runWorker(t, worker)
	select {
	case <-entered:
	case <-time.After(4 * time.Second):
		t.Fatal("provider was not called")
	}
	assertCounts := func(want string) {
		t.Helper()
		deadline := time.Now().Add(4 * time.Second)
		for {
			r := request(mux, http.MethodGet, "/api/deliveries/"+id, "")
			var got, expected map[string]int
			var raw map[string]json.RawMessage
			if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &raw) != nil {
				t.Fatalf("bad status: %d %s", r.Code, r.Body)
			}
			delete(raw, "delivery_id")
			delete(raw, "worker_stalled")
			data, _ := json.Marshal(raw)
			if json.Unmarshal(data, &got) != nil || json.Unmarshal([]byte(want), &expected) != nil {
				t.Fatal("invalid counts")
			}
			if reflect.DeepEqual(got, expected) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("want %s, got %s", want, r.Body)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	assertCounts(`{"queued":0,"processing":1,"retrying":0,"sent":0,"failed":1,"uncertain":0,"skipped":0}`)
	close(release)
	assertCounts(`{"queued":0,"processing":0,"retrying":1,"sent":0,"failed":1,"uncertain":0,"skipped":0}`)
	assertCounts(`{"queued":0,"processing":0,"retrying":0,"sent":1,"failed":1,"uncertain":0,"skipped":0}`)
}
