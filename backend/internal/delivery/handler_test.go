package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
)

var fixtureTime = time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)

const approvalBody = `{"segment":{"city":"İstanbul","lookback_days":30},"draft":{"sms":"Approved SMS","email_subject":"Approved subject","email_body":"Approved body"}}`

func TestStartQueuesOnlyConsentingMatchesFromApprovedSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		var sent []Message
		mux := testServer(t, []audience.User{
			{ID: "sms-user", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true},
			{ID: "email-user", City: "İstanbul", AddedToCartAt: fixtureTime.AddDate(0, 0, -30), EmailConsent: true},
			{ID: "no-consent", City: "İstanbul", AddedToCartAt: fixtureTime},
			{ID: "outside", City: "Ankara", AddedToCartAt: fixtureTime, SMSConsent: true, EmailConsent: true},
			{ID: "purchased", City: "İstanbul", AddedToCartAt: fixtureTime, PurchasedAt: fixtureTime, SMSConsent: true},
		}, func(ctx context.Context, message Message) error {
			select {
			case <-release:
				sent = append(sent, message)
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
		id := approve(t, mux, approvalBody)
		approve(t, mux, strings.ReplaceAll(approvalBody, "Approved", "Newer"))
		initial := readStatus(t, start(mux, id), http.StatusAccepted)
		if initial != (Status{DeliveryID: initial.DeliveryID, Queued: 2}) {
			t.Fatalf("unexpected initial state: %+v", initial)
		}
		synctest.Wait()
		if got := status(t, mux, initial.DeliveryID); got != initial {
			t.Fatalf("pending send must remain queued: %+v", got)
		}
		close(release)
		synctest.Wait()
		if got := status(t, mux, initial.DeliveryID); got != (Status{DeliveryID: initial.DeliveryID, Sent: 2}) {
			t.Fatalf("unexpected final state: %+v", got)
		}
		if len(sent) != 2 || sent[0] != (Message{UserID: "sms-user", Channel: "sms", Body: "Approved SMS"}) ||
			sent[1] != (Message{UserID: "email-user", Channel: "email", Subject: "Approved subject", Body: "Approved body"}) {
			t.Fatalf("unexpected deliveries: %+v", sent)
		}
	})
}

func TestConcurrentStartsShareOneDelivery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		mux := testServer(t, []audience.User{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, SMSConsent: true}}, func(context.Context, Message) error {
			calls++
			return nil
		})
		id := approve(t, mux, approvalBody)
		var wait sync.WaitGroup
		var responses [8]*httptest.ResponseRecorder
		for i := range responses {
			wait.Go(func() { responses[i] = start(mux, id) })
		}
		wait.Wait()
		first := readStatus(t, responses[0], http.StatusAccepted)
		for _, response := range responses[1:] {
			if got := readStatus(t, response, http.StatusAccepted); got.DeliveryID != first.DeliveryID {
				t.Fatalf("created a second delivery: %+v", got)
			}
		}
		synctest.Wait()
		if got := readStatus(t, start(mux, id), http.StatusAccepted); got != (Status{DeliveryID: first.DeliveryID, Sent: 1}) || calls != 1 {
			t.Fatalf("duplicate start: state %+v, provider calls %d", got, calls)
		}
	})
}

func TestRejectInvalidStartAndUnknownDelivery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mux := testServer(t, nil, func(context.Context, Message) error {
			t.Error("invalid request reached the provider")
			return nil
		})
		for _, tc := range []struct {
			body string
			want int
		}{
			{`{}`, 400}, {`{"approval_id":" "}`, 400}, {`{`, 400},
			{`{"approval_id":"missing","draft":{}}`, 400},
			{`{"approval_id":"missing"}{}`, 400},
			{`{"approval_id":"missing"}`, 404},
		} {
			response := request(mux, http.MethodPost, "/api/deliveries", tc.body)
			if response.Code != tc.want || strings.Contains(response.Body.String(), "delivery_id") {
				t.Errorf("for %s want %d without delivery ID; got %d %s", tc.body, tc.want, response.Code, response.Body)
			}
		}
		if response := request(mux, http.MethodGet, "/api/deliveries/missing", ""); response.Code != 404 {
			t.Fatalf("unknown delivery: got %d", response.Code)
		}
		synctest.Wait()
	})
}

func TestNoRecipientsAndProviderFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mux := testServer(t, []audience.User{{ID: "eligible", City: "İstanbul", AddedToCartAt: fixtureTime, EmailConsent: true}}, func(context.Context, Message) error {
			return errors.New("provider rejected the message")
		})
		empty := readStatus(t, start(mux, approve(t, mux, strings.Replace(approvalBody, "İstanbul", "Ankara", 1))), http.StatusAccepted)
		if empty != (Status{DeliveryID: empty.DeliveryID}) {
			t.Fatalf("no eligible recipients: %+v", empty)
		}
		failed := readStatus(t, start(mux, approve(t, mux, approvalBody)), http.StatusAccepted)
		synctest.Wait()
		if got := status(t, mux, failed.DeliveryID); got != (Status{DeliveryID: failed.DeliveryID, Failed: 1}) {
			t.Fatalf("expected failed delivery, got %+v", got)
		}
	})
}

func testServer(t *testing.T, users []audience.User, send func(context.Context, Message) error) *http.ServeMux {
	t.Helper()
	approvals := approval.NewHandler()
	mux := http.NewServeMux()
	mux.Handle("POST /api/approvals", approvals)
	handler := NewHandler(approvals, users, func() time.Time { return fixtureTime }, send)
	handler.Register(mux)
	go handler.Run(t.Context())
	return mux
}

func approve(t *testing.T, mux http.Handler, body string) string {
	t.Helper()
	response := request(mux, http.MethodPost, "/api/approvals", body)
	var result struct {
		ID string `json:"approval_id"`
	}
	if response.Code != http.StatusCreated || json.Unmarshal(response.Body.Bytes(), &result) != nil || result.ID == "" {
		t.Fatalf("approval failed: %d %s", response.Code, response.Body)
	}
	return result.ID
}

func start(mux http.Handler, id string) *httptest.ResponseRecorder {
	return request(mux, http.MethodPost, "/api/deliveries", `{"approval_id":"`+id+`"}`)
}

func status(t *testing.T, mux http.Handler, id string) Status {
	t.Helper()
	return readStatus(t, request(mux, http.MethodGet, "/api/deliveries/"+id, ""), http.StatusOK)
}

func readStatus(t *testing.T, response *httptest.ResponseRecorder, code int) Status {
	t.Helper()
	var result Status
	if response.Code != code || json.Unmarshal(response.Body.Bytes(), &result) != nil || result.DeliveryID == "" {
		t.Fatalf("want %d with delivery status; got %d %s", code, response.Code, response.Body)
	}
	return result
}

func request(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
	return response
}
