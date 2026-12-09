package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCatalogEvalScoresRepairAndStopsBeforeOverspend(t *testing.T) {
	var counts, calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/messages/count_tokens":
			counts.Add(1)
			fmt.Fprint(w, `{"input_tokens":100}`)
		case "/v1/messages":
			n := calls.Add(1)
			if n == 1 {
				fmt.Fprint(w, message(`{"outcome":"segment","conditions":[]}`))
				return
			}
			fmt.Fprint(w, message(`{"outcome":"segment","conditions":[{"field":"city","op":"in","values":["B","A"]},{"event":"purchase","op":"exists","window":{"type":"last_days","days":7}}]}`))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	rate := price{Input: 2, Output: 10}
	b := budget{Max: 43_000}
	cfg := model{ID: "claude-sonnet-5-5", Effort: "low"}
	c := fixture{ID: "order", Brief: "synthetic", Outcome: "accepted", Segment: []byte(`{"conditions":[{"event":"purchase","op":"exists","window":{"type":"last_days","days":7}},{"field":"city","op":"in","values":["A","B"]}]}`)}
	got, err := evaluate(t.Context(), server.URL, "fixture-key", cfg, rate, &b, c, "audience")
	if err != nil || !got.Pass || got.FirstPass || len(got.Attempts) != 2 || b.Used != 600 {
		t.Fatalf("unexpected result: %+v, used=%d, err=%v", got, b.Used, err)
	}
	b.Max = b.Used + 41_000
	got, err = evaluate(t.Context(), server.URL, "fixture-key", cfg, rate, &b, c, "audience")
	if err != errBudget || got.Pass || calls.Load() != 2 || counts.Load() != 3 {
		t.Fatalf("budget did not stop generation: %+v, %v, counts=%d, calls=%d", got, err, counts.Load(), calls.Load())
	}
}

func TestScoreRejectsMissingConditionAndWrongClarification(t *testing.T) {
	expected := []byte(`{"conditions":[{"field":"city","op":"eq","values":["Ankara"]},{"event":"purchase","op":"exists","window":{"type":"last_days","days":7}}]}`)
	actual := []byte(`{"conditions":[{"field":"city","op":"eq","values":["Ankara"]}]}`)
	if scoreAudience(fixture{Outcome: "accepted", Segment: expected}, actual, nil) || scoreAudience(fixture{Outcome: "clarify"}, nil, fmt.Errorf("provider failed")) {
		t.Fatal("incorrect output passed")
	}
}

func TestDraftChecksLengthGroundingAndURL(t *testing.T) {
	d := draftChecks("%30 indirim", strings.Repeat("a", 161), strings.Repeat("a", 81), "%35 indirim https://example.invalid")
	if d.SMSLimit || d.SubjectLimit || d.Grounded || !d.HasURL || d.Pass() {
		t.Fatalf("unexpected checks: %+v", d)
	}
}

func TestDryPlanDoesNotContactProviderOrWriteResults(t *testing.T) {
	t.Chdir("../..")
	var called atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called.Add(1) }))
	defer provider.Close()
	dir := t.TempDir()
	var out bytes.Buffer
	env := map[string]string{"ANTHROPIC_API_KEY": "fixture-key", "YES": "0"}
	err := run(t.Context(), &out, func(name string) string { return env[name] }, provider.URL, dir)
	files, readErr := os.ReadDir(dir)
	if err != nil || readErr != nil || len(files) != 0 || called.Load() != 0 || !strings.Contains(out.String(), "132 işlem") {
		t.Fatalf("dry run: err=%v, readErr=%v, files=%v, calls=%d, out=%s", err, readErr, files, called.Load(), out.String())
	}
}

func TestEvalDraftRecordsSSEUsageAndUncertainUsage(t *testing.T) {
	for _, known := range []bool{true, false} {
		t.Run(fmt.Sprint(known), func(t *testing.T) {
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/messages/count_tokens" {
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `{"input_tokens":100}`)
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				send := func(event, text string) { fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, text) }
				send("message_start", `{"type":"message_start","message":{"type":"message","role":"assistant","content":[],"usage":{"input_tokens":100,"output_tokens":0}}}`)
				send("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
				text, _ := json.Marshal(`{"sms":["Merhaba"],"email_subject":["Koleksiyon"],"email_body":["Yeni ürünleri keşfet."]}`)
				send("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":`+string(text)+`}}`)
				send("content_block_stop", `{"type":"content_block_stop","index":0}`)
				if known {
					send("message_delta", `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":10}}`)
				} else {
					send("message_delta", `{"type":"message_delta","delta":{"stop_reason":"end_turn"}}`)
				}
				send("message_stop", `{"type":"message_stop"}`)
			}))
			defer provider.Close()
			b := budget{Max: 100_000}
			r, err := evaluate(t.Context(), provider.URL, "fixture-key", model{"claude-sonnet-5-5", "low"}, price{2, 10}, &b, fixture{Brief: "Koleksiyonu duyur."}, "draft")
			if err != nil || !r.FirstPass || len(r.Attempts) != 1 || r.Attempts[0].UsageKnown != known {
				t.Fatalf("unexpected draft result: %+v, %v", r, err)
			}
			if (known && b.Used != 300) || (!known && b.Used <= 300) {
				t.Fatalf("incorrect charge or reservation: %d", b.Used)
			}
		})
	}
}

func TestBudgetStopWritesSafePartialReports(t *testing.T) {
	t.Chdir("../..")
	var called atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called.Add(1) }))
	defer provider.Close()
	dir := t.TempDir()
	env := map[string]string{"YES": "1", "EVAL_MAX_USD": "0.000010", "ANTHROPIC_API_KEY": "fixture-key-do-not-record"}
	err := run(t.Context(), io.Discard, func(name string) string { return env[name] }, provider.URL, dir)
	if err != errBudget || called.Load() != 0 {
		t.Fatalf("expected budget stop without HTTP: %v (%d calls)", err, called.Load())
	}
	for _, ext := range []string{".md", ".jsonl"} {
		matches, _ := filepath.Glob(filepath.Join(dir, "*"+ext))
		if len(matches) != 1 {
			t.Fatalf("expected one %s report, got %v", ext, matches)
		}
		data, err := os.ReadFile(matches[0])
		if err != nil || strings.Contains(string(data), env["ANTHROPIC_API_KEY"]) {
			t.Fatalf("missing or unsafe report: %v", err)
		}
	}
}

func message(text string) string {
	return fmt.Sprintf(`{"type":"message","role":"assistant","stop_reason":"end_turn","content":[{"type":"text","text":%q}],"usage":{"input_tokens":100,"output_tokens":10}}`, text)
}
