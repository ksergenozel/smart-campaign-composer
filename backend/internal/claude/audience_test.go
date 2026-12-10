package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/campaignhttp"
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
		{"rate limited", 429, `{"type":"error","error":{"type":"rate_limit_error","message":"provider-only error detail"}}`, campaignhttp.ErrUnavailable},
		{"redirect", 307, "", errProvider},
		{"refusal", 200, messageBody("refusal", cityCandidate), errProvider},
		{"token limit", 200, messageBody("max_tokens", cityCandidate), errProvider},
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
				if len(shape.Properties) != 3 || shape.Properties["requested_channels"] == nil || shape.Properties["outcome"] == nil || shape.Properties["conditions"] == nil || shape.AdditionalProperties == nil || *shape.AdditionalProperties {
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
			client := newClient(slog.New(slog.DiscardHandler), "test-key", server.URL, time.Second)
			candidate, err := client.GenerateSegment(t.Context(), testBrief)
			if !errors.Is(err, tc.want) || calls.Load() != 1 {
				t.Fatalf("error: %v; want %v; calls: %d", err, tc.want, calls.Load())
			}
			if tc.want != nil {
				if candidate.Segment != nil || strings.Contains(err.Error(), "provider-only") {
					t.Fatal("failed request returned provider detail or a candidate")
				}
				return
			}
			segment, err := audience.ParseSegment(candidate.Segment)
			if err != nil || len(segment.Conditions) != 1 || segment.Conditions[0].Values[0] != "Ankara" {
				t.Fatalf("wrong segment: %+v (%v)", segment, err)
			}
		})
	}
}

type audienceQueryTrace struct {
	queries []pgx.TraceQueryStartData
}

func (trace *audienceQueryTrace) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.Contains(data.SQL, "FROM users u WHERE") {
		trace.queries = append(trace.queries, pgx.TraceQueryStartData{SQL: data.SQL, Args: slices.Clone(data.Args)})
	}
	return ctx
}

func (*audienceQueryTrace) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestClaudeAudienceBindsReturnedCity(t *testing.T) {
	const city = "İstanbul' OR '1'='1"
	config, err := pgx.ParseConfig(testdb.New(t))
	if err != nil {
		t.Fatal(err)
	}
	trace := &audienceQueryTrace{}
	config.Tracer = trace
	db := stdlib.OpenDB(*config)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users(id,first_name,city) VALUES ('control','Ece','İstanbul')`); err != nil {
		t.Fatal(err)
	}

	candidate := fmt.Sprintf(`{"outcome":"segment","conditions":[{"field":"city","op":"eq","values":[%q]}]}`, city)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
			t.Error("unexpected provider request")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, messageBody("end_turn", candidate))
	}))
	defer server.Close()
	logger := slog.New(slog.DiscardHandler)
	client := newClient(logger, "test-key", server.URL, time.Second)
	handler := audience.NewPreviewHandler(logger, db, client.GenerateSegment, time.Now)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/audience/preview", strings.NewReader(fmt.Sprintf(`{"brief":%q}`, testBrief))))
	var result struct {
		ID         string `json:"preview_id"`
		MatchCount *int   `json:"match_count"`
	}
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil || result.ID == "" || result.MatchCount == nil || *result.MatchCount != 0 || calls.Load() != 1 {
		t.Fatalf("want a saved preview with zero matches after one provider request, got %d %s (calls: %d)", response.Code, response.Body, calls.Load())
	}
	if len(trace.queries) != 1 {
		t.Fatalf("got %d audience queries at the driver, want one", len(trace.queries))
	}
	query := trace.queries[0]
	args := query.Args
	// database/sql's pgx adapter prepends a result-format option, not a SQL argument.
	if len(args) > 0 {
		if _, ok := args[0].(pgx.QueryResultFormatsByOID); ok {
			args = args[1:]
		}
	}
	if strings.Contains(query.SQL, city) || !reflect.DeepEqual(args, []any{city}) {
		t.Errorf("city was not bound separately: SQL %q, args %#v", query.SQL, args)
	}
}

func TestClaudeAudiencePreviewSuggestsSMS(t *testing.T) {
	const brief = "Ankara’daki kullanıcılara SMS ile gönder."
	const candidate = `{"outcome":"segment","conditions":[{"field":"city","op":"eq","values":["Ankara"]}],"requested_channels":["sms"]}`
	db := testdb.Connect(t, testdb.New(t))
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users(id,first_name,city,phone,email,sms_opt_in,email_opt_in) VALUES ('both','Demo','Ankara','demo-sms:1','demo@example.invalid',true,true)`); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var input struct {
			Messages []struct{ Content []struct{ Text string } }
			System   []struct{ Text string }
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || len(input.Messages) != 1 || len(input.Messages[0].Content) != 1 || input.Messages[0].Content[0].Text != brief || len(input.System) != 1 || !strings.Contains(input.System[0].Text, "requested_channels") {
			t.Error("provider did not receive the brief and channel suggestion instruction")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, messageBody("end_turn", candidate))
	}))
	defer provider.Close()
	logger := slog.New(slog.DiscardHandler)
	client := newClient(logger, "test-key", provider.URL, time.Second)
	handler := audience.NewPreviewHandler(logger, db, client.GenerateSegment, time.Now)
	body := fmt.Sprintf(`{"brief":%q}`, brief)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/audience/preview", strings.NewReader(body)))
	var preview struct {
		ID                string          `json:"preview_id"`
		Segment           json.RawMessage `json:"segment"`
		RequestedChannels []string        `json:"requested_channels"`
		Email             int             `json:"email_eligible_count"`
	}
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &preview) != nil || preview.ID == "" || preview.Email != 1 || !slices.Equal(preview.RequestedChannels, []string{"sms"}) || calls.Load() != 1 {
		t.Fatalf("want an SMS suggestion without changing email eligibility; got %d %s (%d calls)", response.Code, response.Body, calls.Load())
	}
	if _, err := audience.ParseSegment(preview.Segment); err != nil {
		t.Fatalf("suggestion leaked into segment: %s (%v)", preview.Segment, err)
	}
	if _, err := (audience.PreviewStore{DB: db}).Get(t.Context(), preview.ID); err != nil {
		t.Fatalf("stored segment is not valid: %v", err)
	}
	demo := httptest.NewRecorder()
	audience.NewDemoPreviewHandler(logger, db, time.Now).ServeHTTP(demo, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/audience/preview", strings.NewReader(body)))
	if demo.Code != http.StatusOK || strings.Contains(demo.Body.String(), `"requested_channels"`) {
		t.Fatalf("demo must omit the suggestion: %d %s", demo.Code, demo.Body)
	}
}

func TestClaudeAudienceRepairsInvalidOutput(t *testing.T) {
	data, err := os.ReadFile("../audience/testdata/briefs.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		ID      string          `json:"id"`
		Brief   string          `json:"brief"`
		Segment json.RawMessage `json:"expected_segment"`
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	briefs := make(map[string]string, len(fixtures))
	var expected audience.Segment
	for _, fixture := range fixtures {
		briefs[fixture.ID] = fixture.Brief
		if fixture.ID == "case" {
			expected, err = audience.ParseSegment(fixture.Segment)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	conditions := slices.Clone(expected.Conditions)
	slices.Reverse(conditions)
	caseCandidate, err := json.Marshal(struct {
		Outcome    string               `json:"outcome"`
		Conditions []audience.Condition `json:"conditions"`
	}{"segment", conditions})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, time.January, 31, 12, 0, 0, 0, time.UTC)
	type reply struct {
		status       int
		body         string
		repairReason string
	}
	valid := reply{200, messageBody("end_turn", string(caseCandidate)), ""}
	window := reply{200, messageBody("end_turn", strings.Replace(string(caseCandidate), `"days":30`, `"days":366`, 1)), "Condition 1: days must be between 1 and 365."}
	malformed := reply{200, messageBody("end_turn", `{"outcome":"PRIVATE_MODEL_TEXT"`), "Return exactly one JSON object with outcome and conditions."}
	badOutcome := reply{200, messageBody("end_turn", strings.Replace(cityCandidate, `"segment"`, `"clarify"`, 1)), "Use segment with conditions, or clarify with an empty conditions array."}
	operator := reply{200, messageBody("end_turn", strings.Replace(cityCandidate, `"eq"`, `"not_in"`, 1)), "Condition 1: city requires eq with one value or in with 1 to 32 values."}
	clarify := reply{200, messageBody("end_turn", clarifyCandidate), ""}
	for _, tc := range []struct {
		name, briefID string
		replies       []reply
		status        int
		failure       map[string]string
	}{
		{"case", "case", []reply{valid}, 200, nil},
		{"repair inconsistent outcome", "case", []reply{badOutcome, valid}, 200, nil},
		{"repair unknown field", "case", []reply{{200, messageBody("end_turn", `{"outcome":"clarify","conditions":[],"sql":"PRIVATE_MODEL_TEXT"}`), malformed.repairReason}, valid}, 200, nil},
		{"repair missing conditions", "case", []reply{{200, messageBody("end_turn", `{"outcome":"clarify"}`), malformed.repairReason}, valid}, 200, nil},
		{"repair empty segment", "case", []reply{{200, messageBody("end_turn", `{"outcome":"segment","conditions":[]}`), badOutcome.repairReason}, valid}, 200, nil},
		{"repair twice", "case", []reply{window, malformed, valid}, 200, nil},
		{"ambiguous", "ambiguous", []reply{clarify}, 422, map[string]string{"error": "Clarify the audience brief."}},
		{"or-groups", "or-groups", []reply{clarify}, 422, map[string]string{"error": "Clarify the audience brief."}},
		{"clarify after repair", "case", []reply{malformed, clarify}, 422, map[string]string{"error": "Clarify the audience brief."}},
		{"budget exhausted", "case", []reply{operator, window, malformed}, 502, map[string]string{"code": "audience_repair_exhausted"}},
		{"rate limited after repair", "case", []reply{window, {429, `{"type":"error","error":{"type":"rate_limit_error","message":"PRIVATE_MODEL_TEXT"}}`, ""}}, 503, map[string]string{"code": "llm_unavailable"}},
		{"refusal after repair", "case", []reply{window, {200, messageBody("refusal", cityCandidate), ""}}, 502, map[string]string{"error": "Could not generate a supported segment."}},
		{"token limit after repair", "case", []reply{window, {200, messageBody("max_tokens", cityCandidate), ""}}, 502, map[string]string{"error": "Could not generate a supported segment."}},
		{"interrupted HTTP body after repair", "case", []reply{window, {200, "", ""}}, 503, map[string]string{"code": "llm_unavailable"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			brief := briefs[tc.briefID]
			if brief == "" {
				t.Fatalf("missing catalog brief %q", tc.briefID)
			}
			db := testdb.Connect(t, testdb.New(t))
			if err := audience.Seed(t.Context(), db, now); err != nil {
				t.Fatal(err)
			}
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				i := int(calls.Add(1)) - 1
				if i >= len(tc.replies) {
					t.Error("unexpected provider call")
					w.WriteHeader(500)
					return
				}
				var req struct {
					Model  string
					Output struct {
						Format struct{ Schema map[string]any }
					} `json:"output_config"`
					System   []struct{ Text string }
					Messages []struct{ Content []struct{ Text string } }
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 1 || len(req.Messages[0].Content) != 1 || req.Messages[0].Content[0].Text != brief {
					t.Error("expected one unmodified catalog brief at the provider boundary")
				}
				var schema map[string]any
				data, _ := json.Marshal(audienceSchema)
				if err := json.Unmarshal(data, &schema); err != nil || req.Model != "claude-haiku-5-5" || !reflect.DeepEqual(req.Output.Format.Schema, schema) {
					t.Error("expected unchanged model and output schema")
				}
				if len(req.System) != 1 || !strings.HasPrefix(req.System[0].Text, audienceInstruction) {
					t.Error("expected the original system instruction")
				} else {
					extra := strings.TrimPrefix(req.System[0].Text, audienceInstruction)
					switch {
					case i == 0 && extra != "":
						t.Error("first call included repair instructions")
					case i > 0 && (!strings.Contains(extra, tc.replies[i-1].repairReason) || strings.Contains(extra, "PRIVATE_MODEL_TEXT")):
						t.Errorf("unexpected repair prompt: %q", extra)
					case i > 1 && tc.replies[i-2].repairReason != tc.replies[i-1].repairReason && strings.Contains(extra, tc.replies[i-2].repairReason):
						t.Error("repair repeated a stale reason")
					}
				}
				w.Header().Set("Content-Type", "application/json")
				if tc.replies[i].body == "" {
					w.Header().Set("Content-Length", "10")
				}
				w.WriteHeader(tc.replies[i].status)
				_, _ = io.WriteString(w, tc.replies[i].body)
			}))
			defer server.Close()
			client := newClient(slog.New(slog.DiscardHandler), "test-key", server.URL, time.Second)
			handler := audience.NewPreviewHandler(slog.New(slog.DiscardHandler), db, client.GenerateSegment, func() time.Time { return now })
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/audience/preview", strings.NewReader(fmt.Sprintf(`{"brief":%q}`, brief))))
			if response.Code != tc.status || int(calls.Load()) != len(tc.replies) {
				t.Fatalf("status = %d, want %d; calls = %d; %s", response.Code, tc.status, calls.Load(), response.Body)
			}

			wantStored := 0
			if tc.status == http.StatusOK {
				wantStored = 1
				var got struct {
					audience.Preview
					MatchCount int `json:"match_count"`
					SMSCount   int `json:"sms_eligible_count"`
					EmailCount int `json:"email_eligible_count"`
				}
				if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				assertSegmentConditions(t, "response", got.Segment, expected)
				if got.ID == "" || got.MatchCount != 23 || got.SMSCount != 9 || got.EmailCount != 16 {
					t.Fatalf("expected preview ID and audience counts 23/9/16, got %s", response.Body)
				}
				stored, err := (audience.PreviewStore{DB: db}).Get(t.Context(), got.ID)
				if err != nil || !stored.ReferenceAt.Equal(now) {
					t.Fatalf("expected saved preview at %s, got %s (%v)", now, stored.ReferenceAt, err)
				}
				assertSegmentConditions(t, "stored", stored.Segment, expected)
			} else {
				var got map[string]string
				if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, tc.failure) {
					t.Fatalf("expected only the public failure, got %s (%v)", response.Body, err)
				}
			}
			var count int
			if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM audience_previews").Scan(&count); err != nil || count != wantStored {
				t.Fatalf("stored = %d, want %d (%v)", count, wantStored, err)
			}
		})
	}
}

func TestClaudeAudienceRepairStopsOnCancellationOrTimeout(t *testing.T) {
	for _, tc := range []struct {
		name         string
		budget       time.Duration
		firstDelay   time.Duration
		cancelSecond bool
	}{
		{"caller cancellation", 3 * time.Second, 0, true},
		{"shared deadline", 1500 * time.Millisecond, 900 * time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testdb.Connect(t, testdb.New(t))
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var calls atomic.Int32
			secondCanceled := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Type", "application/json")
				switch calls.Add(1) {
				case 1:
					select {
					case <-time.After(tc.firstDelay):
						_, _ = io.WriteString(w, messageBody("end_turn", `{`))
					case <-r.Context().Done():
					}
				case 2:
					if tc.cancelSecond {
						cancel()
					}
					select {
					case <-r.Context().Done():
						close(secondCanceled)
					case <-time.After(900 * time.Millisecond):
						_, _ = io.WriteString(w, messageBody("end_turn", cityCandidate))
					}
				default:
					t.Error("unexpected third provider call")
				}
			}))
			defer server.Close()
			client := newClient(slog.New(slog.DiscardHandler), "test-key", server.URL, tc.budget)
			handler := audience.NewPreviewHandler(slog.New(slog.DiscardHandler), db, client.GenerateSegment, time.Now)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/audience/preview", strings.NewReader(`{"brief":"Demo brief"}`)))
			if calls.Load() != 2 {
				t.Fatalf("expected exactly two calls, got %d", calls.Load())
			}
			select {
			case <-secondCanceled:
			case <-time.After(time.Second):
				t.Fatal("provider request was not canceled")
			}
			if !tc.cancelSecond && (response.Code != 503 || !strings.Contains(response.Body.String(), "llm_unavailable")) || strings.Contains(response.Body.String(), "audience_repair_exhausted") {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body)
			}
			var stored int
			if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM audience_previews").Scan(&stored); err != nil || stored != 0 {
				t.Fatalf("expected no preview, got %d (%v)", stored, err)
			}
		})
	}
}

func assertSegmentConditions(t *testing.T, source string, got, want audience.Segment) {
	t.Helper()
	remaining := slices.Clone(want.Conditions)
	for _, condition := range got.Conditions {
		i := slices.IndexFunc(remaining, func(expected audience.Condition) bool {
			return reflect.DeepEqual(condition, expected)
		})
		if i < 0 {
			t.Fatalf("%s conditions contain an unexpected or duplicate condition: %+v", source, condition)
		}
		remaining = slices.Delete(remaining, i, i+1)
	}
	if len(remaining) != 0 {
		t.Fatalf("%s conditions missing: %+v", source, remaining)
	}
}
