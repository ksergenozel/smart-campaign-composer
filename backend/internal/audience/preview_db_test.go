package audience

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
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
	handler := NewPreviewHandler(slog.New(slog.DiscardHandler), db, GenerateCatalogSegment, func() time.Time { return seedTime.Add(123 * time.Nanosecond) })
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

func TestLargeDemoPreviewCounts(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if err := Seed(t.Context(), db, seedTime); err != nil {
		t.Fatal(err)
	}
	for _, now := range []time.Time{seedTime, seedTime.AddDate(0, 2, 0)} {
		handler := NewDemoPreviewHandler(slog.New(slog.DiscardHandler), db, func() time.Time { return now })
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(`{"brief":"Samsun’daki müşterilere yeni koleksiyonu duyur."}`)))
		var result struct {
			Matches int `json:"match_count"`
			ChannelCounts
			Segment Segment `json:"segment"`
		}
		if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil {
			t.Fatalf("unexpected preview: %d %s", response.Code, response.Body)
		}
		want := Segment{Conditions: []Condition{{Field: "city", Op: "eq", Values: []string{"Samsun"}}}}
		if result.Matches != 350 || result.SMS != 250 || result.Email != 300 || !reflect.DeepEqual(result.Segment, want) {
			t.Fatalf("want Samsun 350/250/300, got %+v", result)
		}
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
			generate := func(context.Context, string) (Candidate, error) {
				return Candidate{Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["` + tc.city + `"]},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":30}}]}`)}, nil
			}
			handler := NewPreviewHandler(slog.New(slog.DiscardHandler), db, generate, func() time.Time { return time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC) })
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
			if len(fields) != 6 || len(fields["language_counts"]) == 0 || len(fields["preview_id"]) == 0 || len(fields["segment"]) == 0 || strings.Contains(response.Body.String(), "Demo ") || strings.Contains(response.Body.String(), "example.invalid") || strings.Contains(response.Body.String(), "+1202555") {
				t.Errorf("preview included unexpected data: %s", response.Body)
			}
		})
	}
}

func TestPreviewCountsByPreferredLanguage(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO users (id,first_name,city,phone,email,sms_opt_in,email_opt_in,preferred_language) VALUES
		('private-both','Private name','İstanbul','+12025550101','private@example.invalid',true,true,'tr'),
		('private-sms','Demo','İstanbul','+12025550102',NULL,true,false,'fr'),
		('private-email','Demo','İstanbul',NULL,'email@example.invalid',false,true,'it'),
		('other-language','Demo','İstanbul','+12025550103',NULL,true,false,'es'),
		('unknown','Demo','İstanbul',NULL,'unknown@example.invalid',false,true,NULL),
		('opted-out','Demo','İstanbul','+12025550104',NULL,false,false,'de'),
		('no-contact','Demo','Ankara',NULL,'   ',true,true,'en')`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		brief, want string
	}{
		{"Ankara'daki kullanıcılara kısa bir tanıtım gönder.", `[{"language":"en","match_count":1,"sms_eligible_count":0,"email_eligible_count":0}]`},
		{"İstanbul test grubu", `[{"language":"de","match_count":1,"sms_eligible_count":0,"email_eligible_count":0},{"language":"es","match_count":1,"sms_eligible_count":1,"email_eligible_count":0},{"language":"fr","match_count":1,"sms_eligible_count":1,"email_eligible_count":0},{"language":"it","match_count":1,"sms_eligible_count":0,"email_eligible_count":1},{"language":"tr","match_count":1,"sms_eligible_count":1,"email_eligible_count":1},{"language":null,"match_count":1,"sms_eligible_count":0,"email_eligible_count":1}]`},
	} {
		generate := func(ctx context.Context, brief string) (Candidate, error) {
			if brief == "İstanbul test grubu" {
				return Candidate{Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]}]}`)}, nil
			}
			return GenerateCatalogSegment(ctx, brief)
		}
		handler := NewPreviewHandler(slog.New(slog.DiscardHandler), db, generate, func() time.Time { return seedTime })
		body, err := json.Marshal(map[string]string{"brief": tc.brief})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(string(body))))
		var fields map[string]json.RawMessage
		if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &fields) != nil || string(fields["language_counts"]) != tc.want {
			t.Fatalf("want language distribution %s, got %d %s", tc.want, response.Code, response.Body)
		}
		for _, private := range []string{"private-both", "Private name", "example.invalid", "+1202555"} {
			if strings.Contains(response.Body.String(), private) {
				t.Errorf("preview exposed private recipient data: %s", response.Body)
			}
		}
	}
}

func TestDemoPreviewUsesCaseCatalogSegment(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if err := Seed(t.Context(), db, seedTime); err != nil {
		t.Fatal(err)
	}
	const body = `{"brief":"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul’daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}`
	want, err := ParseSegment([]byte(`{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":30}},{"event":"purchase","op":"not_exists","window":{"type":"last_days","days":30}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		at       time.Time
		count    int
		channels ChannelCounts
	}{
		{seedTime, 23, ChannelCounts{SMS: 9, Email: 16}},
		// A first preview on the day of a fresh seed must match the seed reference.
		{seedTime.Add(23 * time.Hour), 23, ChannelCounts{SMS: 9, Email: 16}},
	} {
		res := httptest.NewRecorder()
		NewDemoPreviewHandler(slog.New(slog.DiscardHandler), db, func() time.Time { return tc.at }).ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(body)))
		var out struct {
			Preview
			Count int `json:"match_count"`
			ChannelCounts
			Source string `json:"source"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &out); res.Code != 200 || err != nil || out.Source != "demo" || out.Count != tc.count || out.ChannelCounts != tc.channels || !reflect.DeepEqual(out.Segment, want) {
			t.Fatalf("at %s: want demo case with %d recipients, counts %+v and all three rules, got %d %s (%v)", tc.at, tc.count, tc.channels, res.Code, res.Body, err)
		}
		saved, err := (PreviewStore{DB: db}).Get(t.Context(), out.ID)
		if err != nil || !saved.ReferenceAt.Equal(tc.at) || !reflect.DeepEqual(saved.Segment, want) {
			t.Fatalf("wrong persisted preview: %+v (%v)", saved, err)
		}
	}
}

func TestDemoAcceptsFreeBriefWithBoundedAudience(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if err := Seed(t.Context(), db, seedTime); err != nil {
		t.Fatal(err)
	}
	if err := Seed(t.Context(), db, seedTime.Add(48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	handler := NewDemoPreviewHandler(slog.New(slog.DiscardHandler), db, func() time.Time { return seedTime })
	preview := func(brief string) (int, ChannelCounts) {
		t.Helper()
		raw, _ := json.Marshal(map[string]string{"brief": brief})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest("POST", "/api/audience/preview", strings.NewReader(string(raw))))
		var out struct {
			Preview
			Count int `json:"match_count"`
			ChannelCounts
			Languages []LanguageCount `json:"language_counts"`
			Source    string          `json:"source"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &out); res.Code != 200 || err != nil || out.SMS < 50 || out.Email < 50 || len(out.Languages) != 5 || out.Source != "demo" || len(out.Segment.Conditions) != 1 || out.Segment.Conditions[0].Values[0] != "Kocaeli" {
			t.Fatalf("wrong bounded demo: %d %s (%v)", res.Code, res.Body, err)
		}
		if _, err := (PreviewStore{DB: db}).Get(t.Context(), out.ID); err != nil {
			t.Fatalf("mock segment was not persisted: %v", err)
		}
		return out.Count, out.ChannelCounts
	}
	count, initial := preview("Özgün koleksiyonu tanıt, bunu katalogdan seçmedim.")
	if count != 144 {
		t.Fatalf("got %d recipients, want 144", count)
	}
	for _, brief := range []string{
		"Uygun müşterilere bir indirim gönder.",
		"İstanbul'da sepete ekleyenlere veya Ankara'da alışveriş yapanlara gönder.",
	} {
		if count, channels := preview(brief); count != 144 || channels != initial {
			t.Fatalf("expected demo fallback for %q: %d %+v", brief, count, channels)
		}
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET sms_opt_in=false WHERE id='seed-221'`); err != nil {
		t.Fatal(err)
	}
	count, updated := preview("Farklı bir kampanya isteği")
	if count != 144 || updated.SMS != initial.SMS-1 || updated.Email != initial.Email {
		t.Fatalf("expected live consent counts: before=%+v after=%+v, recipients=%d", initial, updated, count)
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
		handler := NewPreviewHandler(slog.New(slog.DiscardHandler), db, func(context.Context, string) (Candidate, error) {
			return Candidate{Segment: json.RawMessage(c.raw)}, c.err
		}, func() time.Time { return seedTime })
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
