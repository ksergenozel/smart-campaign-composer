package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/testdb"
)

type logBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

func TestCampaignLogsContainOnlyOperationalMetadata(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	var logs logBuffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil)).With("service", "api")
	provider := NewMockProvider(db)
	provider.variableDelay = false
	provider.delay = 0
	provider.scenario = func(msg Message) mockOutcome {
		if msg.Channel == "sms" && msg.Attempt == 1 {
			return mockRateLimited
		}
		return mockSuccess
	}
	worker, mux := testServer(t, db, []fixtureUser{{ID: "log-fixture", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true}}, provider.Send, logger)
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET first_name='FixtureName', last_name='FixtureSurname', email='fixture-private@example.invalid', phone='+12025550177' WHERE id='log-fixture'`); err != nil {
		t.Fatal(err)
	}
	mux.Handle("POST /api/audience/preview", audience.NewPreviewHandler(logger, db, func(context.Context, string) (audience.Candidate, error) {
		return audience.Candidate{Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}`)}, nil
	}, func() time.Time { return fixtureTime }))
	r := request(mux, http.MethodPost, "/api/audience/preview", `{"brief":"PRIVATE_BRIEF"}`)
	var preview audience.Preview
	if err := json.Unmarshal(r.Body.Bytes(), &preview); err != nil || r.Code != 200 || preview.ID == "" {
		t.Fatalf("preview failed: %d (%v)", r.Code, err)
	}
	payload := strings.NewReplacer("istanbul", preview.ID, "Approved SMS", "PRIVATE_SMS {{first_name}}", "Approved body", "PRIVATE_EMAIL {{last_name}}").Replace(approvalBody)
	approvalID := approve(t, mux, payload)
	id := readStatus(t, start(mux, approvalID), http.StatusAccepted).DeliveryID
	readStatus(t, start(mux, approvalID), http.StatusAccepted)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }()
	waitForFinished(t, mux, id)
	cancel()
	<-done
	text := logs.String()
	for _, secret := range []string{"FixtureName", "FixtureSurname", "fixture-private@example.invalid", "+12025550177", "PRIVATE_BRIEF", "PRIVATE_SMS", "PRIVATE_EMAIL", "log-fixture", "İstanbul"} {
		if strings.Contains(text, secret) {
			t.Errorf("log contains fixture data %q", secret)
		}
	}
	bounds := map[string]int{"preview_created": 1, "approval_created": 1, "delivery_started": 1, "job_finished": 2}
	decoder := json.NewDecoder(strings.NewReader(text))
	for decoder.More() {
		var event map[string]any
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		name, _ := event["msg"].(string)
		if event["service"] != "api" {
			t.Fatalf("missing service: %v", event)
		}
		switch name {
		case "preview_created":
			if event["preview_id"] != preview.ID || event["match_count"] != float64(1) || event["source"] != "claude" {
				t.Errorf("unexpected preview metadata: %v", event)
			}
		case "approval_created":
			if event["approval_id"] != approvalID || event["campaign_id"] != "" || event["draft_count"] != float64(1) {
				t.Errorf("unexpected approval metadata: %v", event)
			}
		case "delivery_started":
			if event["delivery_id"] != id || event["approval_id"] != approvalID || event["queued"] != float64(2) || event["scheduled"] != false {
				t.Errorf("unexpected delivery metadata: %v", event)
			}
		case "job_finished":
			jobID, _ := event["job_id"].(float64)
			attempts := map[string]float64{"sms": 2, "email": 1}
			channel, _ := event["channel"].(string)
			if jobID <= 0 || event["status"] != "sent" || attempts[channel] == 0 || event["attempts"] != attempts[channel] {
				t.Errorf("unexpected terminal job metadata: %v", event)
			}
		}
		bounds[name]--
	}
	for name, remaining := range bounds {
		if remaining != 0 {
			t.Errorf("event %s count differs by %d", name, remaining)
		}
	}
}
