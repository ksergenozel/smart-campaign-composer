package claude

import (
	"context"
	"encoding/json"
	"fmt"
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

const validDraft = `{"sms":["Merhaba"],"email_subject":["Teklif"],"email_body":["Bugün geçerli."]}`

func sse(w http.ResponseWriter, event, data string) {
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
	_ = http.NewResponseController(w).Flush()
}

func startDraft(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream")
	sse(w, "message_start", `{"type":"message_start","message":{"id":"msg_test","type":"message","role":"assistant","content":[],"model":"claude-haiku-5-5","stop_reason":null,"usage":{"input_tokens":5,"output_tokens":0}}}`)
	sse(w, "content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
}

func draftText(w http.ResponseWriter, text string) {
	encoded, _ := json.Marshal(text)
	sse(w, "content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":`+string(encoded)+`}}`)
}

func finishDraft(w http.ResponseWriter, reason string, stop bool) {
	sse(w, "content_block_stop", `{"type":"content_block_stop","index":0}`)
	sse(w, "message_delta", fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q,"stop_sequence":null},"usage":{"output_tokens":32}}`, reason))
	if stop {
		sse(w, "message_stop", `{"type":"message_stop"}`)
	}
}

type draftEvent struct {
	Type  string
	Field string
	Text  string
	Draft draft.Draft
}

func TestClaudeDraftReceivesTargetLanguage(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			System   []struct{ Text string }
			Messages []struct{ Content []struct{ Text string } }
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.System) != 1 || !strings.Contains(request.System[0].Text, "French") || len(request.Messages) != 1 || len(request.Messages[0].Content) != 1 || request.Messages[0].Content[0].Text != "Sahte brief" {
			t.Errorf("expected French target and original campaign brief: %+v (%v)", request, err)
		}
		startDraft(w)
		draftText(w, `{"sms":["Votre panier"],"email_subject":["Votre offre"],"email_body":["Bonjour !"]}`)
		finishDraft(w, "end_turn", true)
	}))
	defer provider.Close()
	client := newClient(slog.New(slog.DiscardHandler), "test-key", provider.URL, time.Second)
	response := httptest.NewRecorder()
	draft.NewHandler(client.GenerateDraft).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(`{"brief":"Sahte brief","language":"fr"}`)))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"type":"done"`) {
		t.Fatalf("expected validated stream: %d %s", response.Code, response.Body)
	}
}

func TestClaudeDraftReceivesVariant(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			System   []struct{ Text string }
			Messages []struct{ Content []struct{ Text string } }
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.System) != 1 || !strings.Contains(payload.System[0].Text, "Variant B") || !strings.Contains(payload.System[0].Text, "French") || len(payload.Messages) != 1 || len(payload.Messages[0].Content) != 1 || payload.Messages[0].Content[0].Text != "Sahte brief" {
			t.Errorf("expected B instruction, French target and original brief: %+v (%v)", payload, err)
		}
		startDraft(w)
		draftText(w, `{"sms":["Votre panier"],"email_subject":["Votre offre"],"email_body":["Bonjour !"]}`)
		finishDraft(w, "end_turn", true)
	}))
	defer provider.Close()
	client := newClient(slog.New(slog.DiscardHandler), "test-key", provider.URL, time.Second)
	response := httptest.NewRecorder()
	draft.NewHandler(client.GenerateDraft).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(`{"brief":"Sahte brief","language":"fr","variant":"B"}`)))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"type":"done"`) {
		t.Fatalf("expected validated stream: %d %s", response.Code, response.Body)
	}
}

func TestGenerateDraftOnlySelectedChannel(t *testing.T) {
	const body = `{"brief":"Sahte brief","language":"tr","channels":["sms"]}`
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Output struct {
				Format struct {
					Schema struct {
						Properties map[string]json.RawMessage
						Required   []string
					}
				}
			} `json:"output_config"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		schema := input.Output.Format.Schema
		if len(schema.Properties) != 1 || schema.Properties["sms"] == nil || len(schema.Required) != 1 || schema.Required[0] != "sms" {
			t.Error("expected only the selected SMS field in the Claude schema")
		}
		startDraft(w)
		draftText(w, `{"sms":["Merhaba"]}`)
		finishDraft(w, "end_turn", true)
	}))
	defer provider.Close()
	logger := slog.New(slog.DiscardHandler)
	client := newClient(logger, "test-key", provider.URL, time.Second)
	for _, tc := range []struct {
		name    string
		handler http.Handler
	}{
		{"Claude", draft.NewHandler(client.GenerateDraft)},
		{"demo", draft.NewHandler(draft.MockGenerate)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			tc.handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(body)))
			var completed draft.Draft
			decoder := json.NewDecoder(response.Body)
			for {
				var event draftEvent
				if err := decoder.Decode(&event); err == io.EOF {
					break
				} else if err != nil {
					t.Fatal(err)
				}
				switch event.Type {
				case "delta":
					if event.Field != "sms" {
						t.Errorf("unexpected field %s", event.Field)
					}
				case "done":
					completed = event.Draft
				default:
					t.Errorf("unexpected event %+v", event)
				}
			}
			if response.Code != http.StatusOK || completed.SMS == "" || completed.EmailSubject != "" || completed.EmailBody != "" {
				t.Fatalf("want a finished SMS-only draft; got %d %+v", response.Code, completed)
			}
		})
	}
}

func TestGenerateDraftStream(t *testing.T) {
	continueText, finish := make(chan struct{}), make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Stream bool
			Output struct {
				Format struct {
					Type   string
					Schema struct {
						Properties map[string]struct{ Type string }
						Required   []string
					}
				}
			} `json:"output_config"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || !request.Stream || request.Output.Format.Type != "json_schema" {
			t.Error("expected streaming request with JSON output schema")
		}
		shape := request.Output.Format.Schema
		if len(shape.Required) != 3 || shape.Properties["sms"].Type != "array" || shape.Properties["email_body"].Type != "array" || shape.Properties["email_subject"].Type != "array" {
			t.Error("expected three required draft arrays")
		}
		startDraft(w)
		draftText(w, `{"email_body":["Ç`)
		draftText(w, `ok\n",`)
		select {
		case <-continueText:
		case <-r.Context().Done():
			return
		}
		draftText(w, `"iyi"],"sms":["Merhaba", " Deniz"],"email_subject":["Bir \"`)
		draftText(w, `teklif\""]}`)
		select {
		case <-finish:
		case <-r.Context().Done():
			return
		}
		finishDraft(w, "end_turn", true)
	}))
	defer provider.Close()
	client := newClient(slog.New(slog.DiscardHandler), "test-key", provider.URL, 3*time.Second)
	api := httptest.NewServer(draft.NewHandler(client.GenerateDraft))
	defer api.Close()
	response, err := (&http.Client{Timeout: 4 * time.Second}).Post(api.URL+"/api/drafts", "application/json", strings.NewReader(`{"brief":"Sahte brief","language":"tr"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 || response.Header.Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("expected app stream, got %d", response.StatusCode)
	}
	decoder := json.NewDecoder(response.Body)
	read := func() draftEvent {
		t.Helper()
		var event draftEvent
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		return event
	}
	if first := read(); first.Type != "delta" || first.Field != "email_body" || first.Text != "Çok\n" {
		t.Fatalf("unexpected first event: %+v", first)
	}
	close(continueText)
	for _, want := range []draftEvent{
		{Type: "delta", Field: "email_body", Text: "iyi"},
		{Type: "delta", Field: "sms", Text: "Merhaba"},
		{Type: "delta", Field: "sms", Text: " Deniz"},
		{Type: "delta", Field: "email_subject", Text: `Bir "teklif"`},
	} {
		if got := read(); got != want {
			t.Fatalf("event = %+v, want %+v", got, want)
		}
	}
	close(finish)
	want := draft.Draft{SMS: "Merhaba Deniz", EmailSubject: `Bir "teklif"`, EmailBody: "Çok\niyi"}
	if got := read(); got.Type != "done" || got.Draft != want || decoder.Decode(new(draftEvent)) != io.EOF {
		t.Fatalf("unexpected final event: %+v", got)
	}
}

func TestDraftRejectsIncompleteProviderOutput(t *testing.T) {
	for _, tc := range []struct {
		name, text, reason string
		end                string
	}{
		{"partial JSON", strings.TrimSuffix(validDraft, "}"), "end_turn", "stop"},
		{"trailing JSON", validDraft + ` {}`, "end_turn", "stop"},
		{"missing field", `{"sms":["SMS"],"email_subject":["Subject"]}`, "end_turn", "stop"},
		{"duplicate field", strings.TrimSuffix(validDraft, "}") + `,"sms":["Another"]}`, "end_turn", "stop"},
		{"unknown field", strings.TrimSuffix(validDraft, "}") + `,"other":["Another"]}`, "end_turn", "stop"},
		{"wrong type", strings.Replace(validDraft, `["Teklif"]`, `[null]`, 1), "end_turn", "stop"},
		{"refusal", validDraft, "refusal", "stop"},
		{"token limit", validDraft, "max_tokens", "stop"},
		{"missing final event", validDraft, "end_turn", "eof"},
		{"provider error", validDraft, "", "error"},
		{"timeout", validDraft, "", "timeout"},
		{"long SMS", strings.Replace(validDraft, "Merhaba", strings.Repeat("ş", 161), 1), "end_turn", "stop"},
		{"long subject", strings.Replace(validDraft, "Teklif", strings.Repeat("ş", 81), 1), "end_turn", "stop"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				startDraft(w)
				draftText(w, tc.text)
				switch tc.end {
				case "error":
					sse(w, "error", `{"type":"error","error":{"type":"overloaded_error","message":"provider-only error detail"}}`)
				case "timeout":
					<-r.Context().Done()
				default:
					finishDraft(w, tc.reason, tc.end == "stop")
				}
			}))
			defer provider.Close()
			timeout := time.Second
			if tc.end == "timeout" {
				timeout = 150 * time.Millisecond
			}
			client := newClient(slog.New(slog.DiscardHandler), "test-key", provider.URL, timeout)
			response := httptest.NewRecorder()
			draft.NewHandler(client.GenerateDraft).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(`{"brief":"Sahte brief","language":"tr"}`)))
			body := response.Body.String()
			wantCalls, terminal := int32(1), "{\"type\":\"error\"}\n"
			if tc.end == "stop" && tc.reason == "end_turn" {
				wantCalls, terminal = 3, "{\"code\":\"draft_repair_exhausted\",\"type\":\"error\"}\n"
			} else if tc.end == "error" || tc.end == "timeout" {
				terminal = "{\"code\":\"llm_unavailable\",\"type\":\"error\"}\n"
			}
			if response.Code != 200 || calls.Load() != wantCalls || !strings.HasSuffix(body, terminal) || strings.Contains(body, `"type":"done"`) || strings.Contains(body, "provider-only") {
				t.Fatalf("expected %d calls and a safe terminal error, got %d calls, HTTP %d: %s", wantCalls, calls.Load(), response.Code, body)
			}
		})
	}
}

func TestDraftCancellationReachesClaude(t *testing.T) {
	canceled := make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startDraft(w)
		draftText(w, `{"sms":["Merhaba",`)
		<-r.Context().Done()
		close(canceled)
	}))
	defer provider.Close()
	client := newClient(slog.New(slog.DiscardHandler), "test-key", provider.URL, 5*time.Second)
	api := httptest.NewServer(draft.NewHandler(client.GenerateDraft))
	defer api.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, api.URL+"/api/drafts", strings.NewReader(`{"brief":"Sahte brief","language":"tr"}`))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var event draftEvent
	if err := json.NewDecoder(response.Body).Decode(&event); err != nil || event.Type != "delta" {
		t.Fatalf("expected first delta before cancel: %+v (%v)", event, err)
	}
	cancel()
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("provider request was not canceled")
	}
}
