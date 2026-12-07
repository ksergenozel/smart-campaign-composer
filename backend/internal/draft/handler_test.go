package draft

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDraftResponse(t *testing.T) {
	response := postDraft(NewHandler(MockGenerate), `{"brief":"Send a cart reminder"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
	var got struct {
		SMS          string `json:"sms"`
		EmailSubject string `json:"email_subject"`
		EmailBody    string `json:"email_body"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.SMS == "" || got.EmailSubject == "" || got.EmailBody == "" {
		t.Fatalf("incomplete draft: %+v", got)
	}
}

func TestRejectInvalidBrief(t *testing.T) {
	for _, body := range []string{`{"brief":"  "}`, `{"brief":`, `{"brief":"Valid"}{}`, `{"brief":"` + strings.Repeat("a", 17<<10) + `"}`} {
		handler := NewHandler(func(context.Context, string) ([]byte, error) {
			t.Fatal("generation started for an invalid brief")
			return nil, nil
		})
		if response := postDraft(handler, body); response.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", response.Code)
		}
	}
}

func TestValidateProviderOutput(t *testing.T) {
	for _, tc := range []struct {
		name, output string
		want         int
	}{
		{"malformed", `{`, 502},
		{"missing body", `{"sms":"SMS","email_subject":"Subject"}`, 502},
		{"blank sms", `{"sms":" ","email_subject":"Subject","email_body":"Body"}`, 502},
		{"wrong type", `{"sms":42,"email_subject":"Subject","email_body":"Body"}`, 502},
		{"sms too long", draftJSON(strings.Repeat("ş", 161), "Subject"), 502},
		{"subject too long", draftJSON("SMS", strings.Repeat("ş", 81)), 502},
		{"exact limits", draftJSON(strings.Repeat("ş", 160), strings.Repeat("ş", 80)), 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := NewHandler(func(context.Context, string) ([]byte, error) {
				return []byte(tc.output), nil
			})
			response := postDraft(handler, `{"brief":"Create a draft"}`)
			if response.Code != tc.want {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, tc.want, response.Body)
			}
			if tc.want == 502 && strings.Contains(response.Body.String(), `"sms"`) {
				t.Fatalf("invalid output leaked: %s", response.Body)
			}
		})
	}
}

func TestProviderFailureDoesNotExposeDetails(t *testing.T) {
	handler := NewHandler(func(context.Context, string) ([]byte, error) {
		return nil, errors.New("private provider details")
	})
	response := postDraft(handler, `{"brief":"Create a draft"}`)
	if response.Code != http.StatusBadGateway || strings.Contains(response.Body.String(), "private provider details") {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
}

func postDraft(handler http.Handler, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(body)))
	return response
}

func draftJSON(sms, subject string) string {
	return `{"sms":"` + sms + `","email_subject":"` + subject + `","email_body":"Body"}`
}
