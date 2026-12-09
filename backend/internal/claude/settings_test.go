package claude

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestConfiguredModelAndEffortReachProvider(t *testing.T) {
	for _, tc := range []struct {
		name, model, effort, wantModel, wantEffort string
	}{
		{"defaults", "", "", "claude-haiku-5-5", "low"},
		{"configured", "claude-sonnet-5-5", "medium", "claude-sonnet-5-5", "medium"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gotModel, gotEffort string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Model  string `json:"model"`
					Output struct {
						Effort string `json:"effort"`
					} `json:"output_config"`
				}
				if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&request); err != nil {
					t.Error(err)
				}
				gotModel, gotEffort = request.Model, request.Output.Effort
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, messageBody("end_turn", cityCandidate))
			}))
			defer server.Close()
			client, err := newConfiguredClient(slog.New(slog.DiscardHandler), "test-key", server.URL, time.Second, tc.model, tc.effort)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := client.GenerateSegment(context.Background(), "Demo brief"); err != nil {
				t.Fatal(err)
			}
			if gotModel != tc.wantModel || gotEffort != tc.wantEffort {
				t.Fatalf("provider got model %q effort %q, want %q and %q", gotModel, gotEffort, tc.wantModel, tc.wantEffort)
			}
		})
	}
}

func TestInvalidEffortFailsConstruction(t *testing.T) {
	for _, effort := range []string{"xhigh", "minimal", "LOW"} {
		if _, err := New(slog.New(slog.DiscardHandler), "", "", effort); err == nil {
			t.Fatalf("effort %q was accepted", effort)
		}
	}
	if _, err := New(slog.New(slog.DiscardHandler), "", "", "medium"); err != nil {
		t.Fatalf("medium rejected: %v", err)
	}
}
