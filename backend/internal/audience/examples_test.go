package audience

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

// Each demo example must open its own rule in keyless mode, so a reviewer can
// pick a brief instead of typing one and still get a meaningful audience.
func TestDemoExamplesMatchTheirRules(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if err := Seed(t.Context(), db, seedTime); err != nil {
		t.Fatal(err)
	}
	if len(Examples) < 5 {
		t.Fatalf("want at least five demo examples, got %d", len(Examples))
	}
	handler := NewDemoPreviewHandler(slog.New(slog.DiscardHandler), db, func() time.Time { return seedTime })
	seen := map[string]bool{}
	// The catalog should show realistic campaigns: every example combines a
	// location with behaviour, and some use four or more rules.
	complex := 0
	for _, example := range Examples {
		segment, err := ParseSegment(example.Segment)
		if err != nil {
			t.Fatalf("%s: invalid example rule: %v", example.ID, err)
		}
		if len(segment.Conditions) < 2 {
			t.Errorf("%s: want at least two conditions, got %d", example.ID, len(segment.Conditions))
		}
		if len(segment.Conditions) >= 4 {
			complex++
		}
	}
	if complex < 2 {
		t.Errorf("want at least two examples with four or more conditions, got %d", complex)
	}
	for _, example := range Examples {
		t.Run(example.ID, func(t *testing.T) {
			if seen[example.ID] || example.Title == "" || example.Summary == "" || example.Brief == "" {
				t.Fatalf("example needs a unique id, title, summary and brief: %+v", example)
			}
			seen[example.ID] = true
			want, err := ParseSegment(example.Segment)
			if err != nil {
				t.Fatalf("invalid example rule: %v", err)
			}
			body, _ := json.Marshal(map[string]string{"brief": example.Brief})
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", bytes.NewReader(body)))
			var result struct {
				Segment Segment `json:"segment"`
				Matches int     `json:"match_count"`
				ChannelCounts
			}
			if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil {
				t.Fatalf("preview failed: %d %s", response.Code, response.Body)
			}
			if !reflect.DeepEqual(result.Segment, want) {
				t.Fatalf("example opened the wrong rule: %+v", result.Segment)
			}
			// Both channels must have recipients, or the demo hides one channel.
			if result.Matches == 0 || result.SMS == 0 || result.Email == 0 {
				t.Fatalf("example needs SMS and email recipients in the demo data: %+v", result)
			}
		})
	}
}

func TestExamplesEndpointListsCatalog(t *testing.T) {
	mux := http.NewServeMux()
	RegisterExamples(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/audience/examples", nil))
	var result struct {
		Examples []struct {
			ID, Title, Summary, Brief string
		} `json:"examples"`
	}
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil || len(result.Examples) != len(Examples) {
		t.Fatalf("unexpected examples response: %d %s", response.Code, response.Body)
	}
	if result.Examples[0].Brief != Examples[0].Brief {
		t.Fatalf("examples are not returned in catalog order: %+v", result.Examples[0])
	}
}
