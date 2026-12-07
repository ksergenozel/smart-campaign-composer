package audience

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestPreviewRejectsEmptyBriefBeforeGeneration(t *testing.T) {
	handler := NewPreviewHandler(nil, func(context.Context, string) ([]byte, error) {
		t.Fatal("generation started for an empty brief")
		return nil, nil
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
