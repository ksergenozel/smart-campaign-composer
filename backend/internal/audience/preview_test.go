package audience

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestPreviewRejectsEmptyBriefBeforeGeneration(t *testing.T) {
	handler := NewPreviewHandler(slog.New(slog.DiscardHandler), nil, func(context.Context, string) (Candidate, error) {
		t.Fatal("generation started for an empty brief")
		return Candidate{}, nil
	}, time.Now)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/audience/preview", strings.NewReader(`{"brief":"  "}`)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("want 400; got %d %s", response.Code, response.Body)
	}
}

func TestMatchingWindowIncludesStartAndExcludesEnd(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users(id,first_name,city) VALUES ('edge','Ece','Ankara'),('before','Ada','Ankara'),('end','Su','Ankara')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `INSERT INTO events(id,user_id,type,occurred_at) VALUES
 ('edge','edge','cart_add',$1),('before','before','cart_add',$2),('end','end','cart_add',$3)`, seedTime.Add(-24*time.Hour), seedTime.Add(-24*time.Hour-time.Microsecond), seedTime); err != nil {
		t.Fatal(err)
	}
	rules, err := ParseSegment([]byte(`{"conditions":[{"event":"cart_add","op":"exists","window":{"type":"last_days","days":1}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := MatchingUsers(t.Context(), db, rules, seedTime)
	if err != nil || len(got) != 1 || got[0].ID != "edge" {
		t.Fatalf("wrong window: %+v (%v)", got, err)
	}
}

func TestCaseRuleThirtyDayBoundary(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	start := seedTime.AddDate(0, 0, -30)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users(id,first_name,city) VALUES ('on-start','Ece','İstanbul'),('before-start','Ada','İstanbul'),('bought-on-start','Su','İstanbul')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `INSERT INTO events(id,user_id,type,occurred_at) VALUES
		('on-start','on-start','cart_add',$1),
		('before-start','before-start','cart_add',$2),
		('bought-cart','bought-on-start','cart_add',$3),
		('bought','bought-on-start','purchase',$1)`, start, start.Add(-time.Microsecond), seedTime.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	rules, err := ParseSegment([]byte(`{"conditions":[{"field":"city","op":"eq","values":["İstanbul"]},{"event":"cart_add","op":"exists","window":{"type":"last_days","days":30}},{"event":"purchase","op":"not_exists","window":{"type":"last_days","days":30}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	// The window starts exactly 30 days before the reference: a cart there counts, and so does a purchase there.
	got, err := MatchingUsers(t.Context(), db, rules, seedTime)
	if err != nil || len(got) != 1 || got[0].ID != "on-start" {
		t.Fatalf("wrong 30-day boundary: %+v (%v)", got, err)
	}
	got, err = MatchingUsers(t.Context(), db, rules, seedTime.Add(time.Microsecond))
	if err != nil || len(got) != 1 || got[0].ID != "bought-on-start" {
		t.Fatalf("boundary events must leave the window right after it: %+v (%v)", got, err)
	}
}
