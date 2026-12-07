package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/testdb"
)

const testBrief = "Ankara'daki kullanıcılara kısa bir tanıtım gönder."
const cityCandidate = `{"outcome":"segment","conditions":[{"field":"city","op":"eq","values":["Ankara"]}]}`
const clarifyCandidate = `{"outcome":"clarify","conditions":[]}`

func messageBody(stop, content string) string {
	return fmt.Sprintf(`{"id":"msg_test","type":"message","role":"assistant","model":"claude-haiku-5-5","content":[{"type":"text","text":%q}],"stop_reason":%q,"stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":12}}`, content, stop)
}

func TestGenerateSegment(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int
		body string
		want error
	}{
		{"valid", 200, messageBody("end_turn", cityCandidate), nil},
		{"clarify", 200, messageBody("end_turn", clarifyCandidate), audience.ErrClarify},
		{"rate limited", 429, `{"type":"error","error":{"type":"rate_limit_error","message":"provider-only error detail"}}`, errProvider},
		{"redirect", 307, "", errProvider},
		{"refusal", 200, messageBody("refusal", cityCandidate), errProvider},
		{"token limit", 200, messageBody("max_tokens", cityCandidate), errProvider},
		{"truncated candidate", 200, messageBody("end_turn", `{"outcome":`), errProvider},
		{"unknown field", 200, messageBody("end_turn", `{"outcome":"clarify","conditions":[],"sql":"SELECT 1"}`), errProvider},
		{"conflicting conditions", 200, messageBody("end_turn", strings.Replace(cityCandidate, `"segment"`, `"clarify"`, 1)), errProvider},
		{"missing conditions", 200, messageBody("end_turn", `{"outcome":"clarify"}`), errProvider},
		{"no conditions", 200, messageBody("end_turn", `{"outcome":"segment","conditions":[]}`), errProvider},
		{"oversized body", 200, messageBody("end_turn", cityCandidate) + strings.Repeat(" ", 1<<20), errProvider},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" || r.Header.Get("Authorization") != "Bearer test-key" {
					t.Error("unexpected provider request")
				}
				var req struct {
					Model     string `json:"model"`
					MaxTokens int    `json:"max_tokens"`
					Messages  []struct {
						Role    string `json:"role"`
						Content []struct{ Type, Text string }
					}
					System []struct{ Type, Text string }
					Stream bool
					Output struct {
						Effort string
						Format struct {
							Type   string
							Schema struct {
								Properties           map[string]json.RawMessage
								AdditionalProperties *bool `json:"additionalProperties"`
							}
						}
					} `json:"output_config"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					http.Error(w, "invalid test request", 400)
					return
				}
				if req.Model != "claude-haiku-5-5" || req.MaxTokens != 4096 || req.Stream || req.Output.Effort != "low" || req.Output.Format.Type != "json_schema" {
					t.Error("missing model, token limit or output format")
				}
				shape := req.Output.Format.Schema
				if len(shape.Properties) != 2 || shape.Properties["outcome"] == nil || shape.Properties["conditions"] == nil || shape.AdditionalProperties == nil || *shape.AdditionalProperties {
					t.Error("unexpected audience schema")
				}
				if len(req.System) != 1 || req.System[0].Text == "" || len(req.Messages) != 1 || req.Messages[0].Role != "user" || len(req.Messages[0].Content) != 1 || req.Messages[0].Content[0].Text != testBrief {
					t.Error("expected one system instruction and the brief as user text")
				}
				w.Header().Set("Content-Type", "application/json")
				if tc.code == 307 {
					w.Header().Set("Location", "/unexpected")
				}
				w.WriteHeader(tc.code)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			client := newClient("test-key", server.URL, time.Second)
			candidate, err := client.GenerateSegment(t.Context(), testBrief)
			if !errors.Is(err, tc.want) || calls.Load() != 1 {
				t.Fatalf("error: %v; want %v; calls: %d", err, tc.want, calls.Load())
			}
			if tc.want != nil {
				if candidate != nil || strings.Contains(err.Error(), "provider-only") {
					t.Fatal("failed request returned provider detail or a candidate")
				}
				return
			}
			segment, err := audience.ParseSegment(candidate)
			if err != nil || len(segment.Conditions) != 1 || segment.Conditions[0].Values[0] != "Ankara" {
				t.Fatalf("wrong segment: %+v (%v)", segment, err)
			}
		})
	}
}

func TestClaudeAudiencePreview(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	now := time.Now().UTC()
	if err := audience.Seed(t.Context(), db, now); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		candidate string
		status    int
		stored    int
	}{
		{clarifyCandidate, 422, 0},
		{strings.Replace(cityCandidate, `"eq"`, `"not_in"`, 1), 502, 0},
		{cityCandidate, 200, 1},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, messageBody("end_turn", tc.candidate))
		}))
		client := newClient("test-key", server.URL, time.Second)
		handler := audience.NewPreviewHandler(db, client.GenerateSegment, func() time.Time { return now })
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(`{"brief": "Sahte brief"}`)))
		server.Close()
		if response.Code != tc.status {
			t.Fatalf("status = %d, want %d; %s", response.Code, tc.status, response.Body)
		}
		if tc.stored == 1 && (!strings.Contains(response.Body.String(), `"preview_id":"`) || !strings.Contains(response.Body.String(), `"match_count":1`)) {
			t.Fatalf("missing saved preview or known count: %s", response.Body)
		}
		var count int
		if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM audience_previews").Scan(&count); err != nil || count != tc.stored {
			t.Fatalf("stored = %d, want %d (%v)", count, tc.stored, err)
		}
	}
}
