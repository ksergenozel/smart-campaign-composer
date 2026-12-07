package audience

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestPreviewStoresServerReference(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if err := Seed(t.Context(), db, seedTime); err != nil {
		t.Fatal(err)
	}
	handler := NewPreviewHandler(db, GenerateCatalogSegment, func() time.Time { return seedTime.Add(123 * time.Nanosecond) })
	body := `{"brief":"Ankara'daki kullanıcılara kısa bir tanıtım gönder."}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(body)))
	var result struct {
		ID         string  `json:"preview_id"`
		MatchCount int     `json:"match_count"`
		Segment    Segment `json:"segment"`
	}
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &result) != nil || result.ID == "" || result.MatchCount != 1 {
		t.Fatalf("unexpected preview: %d %s", response.Code, response.Body)
	}
	saved, err := (PreviewStore{DB: db}).Get(t.Context(), result.ID)
	if err != nil || !saved.ReferenceAt.Equal(seedTime) || len(saved.Segment.Conditions) != 1 || saved.Segment.Conditions[0].Values[0] != "Ankara" {
		t.Fatalf("unexpected saved preview: %+v (%v)", saved, err)
	}
}

func TestPreviewDoesNotSaveInvalidCandidate(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	for _, c := range []struct {
		raw    string
		err    error
		status int
	}{
		{"", ErrClarify, 422},
		{`{"conditions":[],"reference_at":"2026-01-01"}`, nil, 502},
	} {
		handler := NewPreviewHandler(db, func(context.Context, string) ([]byte, error) { return []byte(c.raw), c.err }, func() time.Time { return seedTime })
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(`{"brief":"Sahte brief"}`)))
		if response.Code != c.status || strings.Contains(response.Body.String(), "preview_id") || strings.Contains(response.Body.String(), "match_count") {
			t.Fatalf("want %d without preview: %d %s", c.status, response.Code, response.Body)
		}
	}
	var count int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM audience_previews").Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid preview persisted: %d (%v)", count, err)
	}
}
