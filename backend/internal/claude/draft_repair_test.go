package claude

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/draft"
)

func TestClaudeDraftRepairsInvalidOutput(t *testing.T) {
	const french = `{"sms":["Bonjour"],"email_subject":["Offre"],"email_body":["Votre offre est prête."]}`
	type reply struct{ text, reason, nextHint string }
	long := reply{strings.Replace(french, "Bonjour", strings.Repeat("ç", 161), 1), "end_turn", "sms: shorten the template to 160 characters or fewer."}
	placeholder := reply{strings.Replace(french, "Bonjour", "{{PRIVATE_MODEL_TEXT}}", 1), "end_turn", "sms: use only {{first_name}} and {{last_name}} as placeholders."}
	suffix := reply{strings.Replace(french, "Bonjour", "{{first_name}}’e", 1), "end_turn", "sms: separate each name placeholder with spaces or punctuation; do not attach suffixes."}
	malformed := reply{`{"PRIVATE_MODEL_TEXT":["x"]}`, "end_turn", "Return exactly one JSON object with sms, email_subject and email_body arrays of strings."}
	offer := reply{strings.Replace(french, "Votre offre est prête.", "Économisez 35 %.", 1), "end_turn", "use only percentages and amounts from the campaign brief."}
	valid := reply{french, "end_turn", ""}
	for _, tc := range []struct {
		name           string
		replies        []reply
		resets, status int
		terminal, code string
	}{
		{"two repairs", []reply{long, placeholder, valid}, 2, 200, "done", ""},
		{"name suffix then valid", []reply{suffix, valid}, 1, 200, "done", ""},
		{"malformed then valid", []reply{malformed, valid}, 1, 200, "done", ""},
		{"unsupported offer then valid", []reply{offer, valid}, 1, 200, "done", ""},
		{"three unsupported offers", []reply{offer, offer, offer}, 2, 200, "error", "draft_repair_exhausted"},
		{"three invalid with deltas", []reply{long, placeholder, long}, 2, 200, "error", "draft_repair_exhausted"},
		{"three invalid without deltas", []reply{malformed, malformed, malformed}, 2, 200, "error", "draft_repair_exhausted"},
		{"malformed but stream ends early", []reply{{malformed.text, "eof", ""}}, 0, 502, "", ""},
		{"malformed but refused", []reply{{malformed.text, "refusal", ""}}, 0, 502, "", ""},
		{"malformed but token limit", []reply{{malformed.text, "max_tokens", ""}}, 0, 502, "", ""},
		{"rate limit during repair", []reply{long, {"", "429", ""}}, 1, 200, "error", "llm_unavailable"},
		{"field size cap", []reply{{strings.Replace(french, "Bonjour", strings.Repeat("x", (64<<10)+1), 1), "end_turn", ""}}, 0, 502, "", ""},
		{"response cap while draining", []reply{{malformed.text + strings.Repeat(" ", maxResponseBytes), "end_turn", ""}}, 0, 502, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				i := int(calls.Add(1)) - 1
				if i >= len(tc.replies) {
					t.Error("unexpected provider call")
					w.WriteHeader(500)
					return
				}
				var req struct {
					Model  string
					Stream bool
					Output struct {
						Format struct {
							Type   string
							Schema struct{ Required []string }
						}
					} `json:"output_config"`
					System   []struct{ Text string }
					Messages []struct{ Content []struct{ Text string } }
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.System) != 1 || len(req.Messages) != 1 || len(req.Messages[0].Content) != 1 || req.Messages[0].Content[0].Text != "Sahte brief" || req.Model != "claude-haiku-5-5" || !req.Stream || req.Output.Format.Type != "json_schema" || len(req.Output.Format.Schema.Required) != 3 {
					t.Error("expected original brief and streaming model/schema")
					w.WriteHeader(400)
					return
				}
				instruction := req.System[0].Text
				if !strings.Contains(instruction, "French") || !strings.Contains(instruction, "Variant B") || strings.Contains(instruction, "PRIVATE_MODEL_TEXT") || strings.Contains(instruction, "35 %") || strings.Contains(instruction, strings.Repeat("ç", 20)) {
					t.Error("language/variant changed or model text was sent back")
				}
				if i > 0 && !strings.Contains(instruction, tc.replies[i-1].nextHint) {
					t.Errorf("unexpected repair instruction %q", instruction)
				}
				if i > 1 && tc.replies[i-2].nextHint != tc.replies[i-1].nextHint && strings.Contains(instruction, tc.replies[i-2].nextHint) {
					t.Error("stale repair instruction")
				}
				current := tc.replies[i]
				if current.reason == "429" {
					w.WriteHeader(429)
					return
				}
				startDraft(w)
				draftText(w, current.text)
				finishDraft(w, current.reason, current.reason != "eof")
			}))
			defer provider.Close()
			client := newClient(slog.New(slog.DiscardHandler), "test-key", provider.URL, time.Second)
			response := httptest.NewRecorder()
			draft.NewHandler(client.GenerateDraft).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(`{"brief":"Sahte brief","language":"fr","variant":"B"}`)))
			if response.Code != tc.status || int(calls.Load()) != len(tc.replies) {
				t.Fatalf("status %d, calls %d: %s", response.Code, calls.Load(), response.Body.String()[:min(500, response.Body.Len())])
			}
			if tc.terminal == "" {
				if strings.Contains(response.Body.String(), "draft_repair_exhausted") {
					t.Fatal(response.Body.String())
				}
				return
			}
			decoder := json.NewDecoder(response.Body)
			resets := 0
			parts := map[string]string{}
			for {
				var event struct {
					Type, Field, Text, Code string
					Draft                   draft.Draft
				}
				if err := decoder.Decode(&event); err != nil {
					t.Fatalf("stream never reached a terminal event: %v", err)
				}
				switch event.Type {
				case "delta":
					parts[event.Field] += event.Text
				case "reset":
					resets++
					clear(parts)
				default:
					if event.Type != tc.terminal || event.Code != tc.code || resets != tc.resets || !errors.Is(decoder.Decode(new(any)), io.EOF) {
						t.Fatalf("wrong final event: %+v, resets %d", event, resets)
					}
					if event.Type == "done" && (event.Draft != (draft.Draft{SMS: "Bonjour", EmailSubject: "Offre", EmailBody: "Votre offre est prête."}) || parts["sms"] != event.Draft.SMS || parts["email_subject"] != event.Draft.EmailSubject || parts["email_body"] != event.Draft.EmailBody) {
						t.Fatalf("contaminated repaired draft: %+v", event.Draft)
					}
					return
				}
			}
		})
	}
}

func TestDraftRepairStopsOnCancellationOrSharedTimeout(t *testing.T) {
	for _, tc := range []struct {
		name               string
		budget, firstDelay time.Duration
		cancelSecond       bool
	}{
		{"caller cancellation", 3 * time.Second, 0, true},
		{"shared deadline", 1500 * time.Millisecond, 850 * time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var calls atomic.Int32
			secondCanceled := make(chan struct{})
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				switch calls.Add(1) {
				case 1:
					select {
					case <-time.After(tc.firstDelay):
						startDraft(w)
						draftText(w, `{"sms":["Draft"]}`)
						finishDraft(w, "end_turn", true)
					case <-r.Context().Done():
					}
				case 2:
					startDraft(w)
					draftText(w, `{"sms":["Another"]}`)
					if tc.cancelSecond {
						cancel()
					}
					select {
					case <-r.Context().Done():
						close(secondCanceled)
					case <-time.After(950 * time.Millisecond):
						finishDraft(w, "end_turn", true)
					}
				default:
					t.Error("unexpected third provider call")
				}
			}))
			defer provider.Close()
			client := newClient(slog.New(slog.DiscardHandler), "test-key", provider.URL, tc.budget)
			response := httptest.NewRecorder()
			draft.NewHandler(client.GenerateDraft).ServeHTTP(response, httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/drafts", strings.NewReader(`{"brief":"Sahte brief","language":"tr"}`)))
			if calls.Load() != 2 {
				t.Fatalf("expected two calls, got %d", calls.Load())
			}
			select {
			case <-secondCanceled:
			case <-time.After(time.Second):
				t.Fatal("provider was not canceled")
			}
			body := response.Body.String()
			if strings.Contains(body, `"type":"done"`) || strings.Contains(body, "draft_repair_exhausted") || !tc.cancelSecond && !strings.HasSuffix(body, "{\"code\":\"llm_unavailable\",\"type\":\"error\"}\n") {
				t.Fatalf("unexpected stream: %s", body)
			}
		})
	}
}

type failDraftWrite struct{ *httptest.ResponseRecorder }

func (w failDraftWrite) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestDraftRepairStopsOnResponseWriteFailure(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		startDraft(w)
		draftText(w, `{"sms":["Part"]}`)
		finishDraft(w, "end_turn", true)
	}))
	defer provider.Close()
	client := newClient(slog.New(slog.DiscardHandler), "test-key", provider.URL, time.Second)
	draft.NewHandler(client.GenerateDraft).ServeHTTP(failDraftWrite{httptest.NewRecorder()}, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(`{"brief":"Sahte brief","language":"tr"}`)))
	if calls.Load() != 1 {
		t.Fatalf("expected one provider call, got %d", calls.Load())
	}
}
