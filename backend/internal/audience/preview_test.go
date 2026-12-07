package audience

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPreviewCountsMatchingUsers(t *testing.T) {
	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	boundary := now.AddDate(0, 0, -30)
	users := []User{
		{City: "İstanbul", AddedToCartAt: now},
		{City: "İstanbul", AddedToCartAt: boundary, PurchasedAt: boundary.Add(-time.Second)},
		{City: "Ankara", AddedToCartAt: now},
		{City: "İstanbul", AddedToCartAt: boundary.Add(-time.Second)},
		{City: "İstanbul", AddedToCartAt: now, PurchasedAt: boundary},
		{City: "İstanbul", AddedToCartAt: now.Add(time.Second)},
		{City: "İstanbul"},
	}
	for _, tc := range []struct {
		city  string
		count int
	}{{"İstanbul", 2}, {"İzmir", 0}} {
		t.Run(tc.city, func(t *testing.T) {
			generate := segmentOutput(`{"city":"` + tc.city + `","lookback_days":30}`)
			response := previewRequest(NewHandler(generate, users, func() time.Time { return now }), `{"brief":"Preview a campaign"}`)
			var got struct {
				Segment struct {
					City string `json:"city"`
					Days int    `json:"lookback_days"`
				} `json:"segment"`
				Count *int `json:"match_count"`
			}
			if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &got) != nil || got.Count == nil || *got.Count != tc.count || got.Segment.City != tc.city || got.Segment.Days != 30 {
				t.Fatalf("want 200, segment %s/30 and count %d; got %d %s", tc.city, tc.count, response.Code, response.Body)
			}
		})
	}
}

func TestPreviewRejectsEmptyBriefBeforeGeneration(t *testing.T) {
	handler := NewHandler(func(context.Context, string) ([]byte, error) {
		t.Fatal("generation started for an empty brief")
		return nil, nil
	}, nil, time.Now)
	response := previewRequest(handler, `{"brief":"  "}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("want 400; got %d %s", response.Code, response.Body)
	}
}

func TestPreviewRejectsUnsupportedSegment(t *testing.T) {
	for _, output := range []string{
		`{`,
		`{"city":"İstanbul","lookback_days":30}{}`,
		`{"city":"İstanbul","lookback_days":30,"operator":"or"}`,
		`{"lookback_days":30}`,
		`{"city":"İstanbul","lookback_days":0}`,
		`{"city":"İstanbul","lookback_days":366}`,
	} {
		t.Run(output, func(t *testing.T) {
			response := previewRequest(NewHandler(segmentOutput(output), nil, time.Now), `{"brief":"Preview a campaign"}`)
			if response.Code != http.StatusBadGateway || strings.Contains(response.Body.String(), `"match_count"`) {
				t.Fatalf("want 502 without a count; got %d %s", response.Code, response.Body)
			}
		})
	}
}

func segmentOutput(output string) func(context.Context, string) ([]byte, error) {
	return func(context.Context, string) ([]byte, error) { return []byte(output), nil }
}

func previewRequest(handler http.Handler, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(body)))
	return response
}
