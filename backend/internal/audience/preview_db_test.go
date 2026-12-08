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

func TestPreviewCountsChannelEligibility(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO users (id,first_name,city,phone,email,sms_opt_in,email_opt_in) VALUES
		('both','Demo both','İstanbul','+12025550101','both@example.invalid',true,true),
		('sms','Demo sms','İstanbul','+12025550102','sms@example.invalid',true,false),
		('email','Demo email','İstanbul','+12025550103','email@example.invalid',false,true),
		('opted-out','Demo opt out','İstanbul','+12025550104','out@example.invalid',false,false),
		('no-contact','Demo no contact','İstanbul',NULL,'   ',true,true),
		('outside','Demo outside','Ankara','+12025550105','outside@example.invalid',true,true);
		INSERT INTO events (id,user_id,type,occurred_at)
		SELECT id,id,'cart_add','2026-01-01T13:00:00Z' FROM users;
		INSERT INTO events (id,user_id,type,occurred_at) VALUES ('another','both','cart_add','2026-01-02T13:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		city                string
		matches, sms, email int
	}{{"İstanbul", 5, 2, 2}, {"İzmir", 0, 0, 0}} {
		t.Run(tc.city, func(t *testing.T) {
			generate := func(context.Context, string) ([]byte, error) {
				return []byte(`{"conditions":[{"field":"city","op":"eq","values":["` + tc.city + `"]},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":30}}]}`), nil
			}
			handler := NewPreviewHandler(db, generate, func() time.Time { return time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC) })
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(`{"brief":"Find a synthetic audience"}`)))
			var fields map[string]json.RawMessage
			if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &fields) != nil {
				t.Fatalf("unexpected preview: %d %s", response.Code, response.Body)
			}
			for key, want := range map[string]int{"match_count": tc.matches, "sms_eligible_count": tc.sms, "email_eligible_count": tc.email} {
				var got *int
				if err := json.Unmarshal(fields[key], &got); err != nil || got == nil || *got != want {
					t.Errorf("%s = %s, want %d", key, fields[key], want)
				}
			}
			if len(fields) != 5 || len(fields["preview_id"]) == 0 || len(fields["segment"]) == 0 || strings.Contains(response.Body.String(), "Demo ") || strings.Contains(response.Body.String(), "example.invalid") || strings.Contains(response.Body.String(), "+1202555") {
				t.Errorf("preview included unexpected data: %s", response.Body)
			}
		})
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
