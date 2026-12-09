package audience

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

func TestMatchingUsersTreatsSQLLikeCitiesAsValues(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users(id,first_name,city) VALUES ('control','Ece','İstanbul')`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, city string }{
		{"quote and boolean expression", "İstanbul' OR '1'='1"},
		{"statement-like text", "'; DROP TABLE users; --"},
		{"placeholder-like text", "$1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(Segment{Conditions: []Condition{{Field: "city", Op: "eq", Values: []string{tc.city}}}})
			if err != nil {
				t.Fatal(err)
			}
			segment, err := ParseSegment(raw)
			if err != nil {
				t.Fatal(err)
			}
			users, err := MatchingUsers(t.Context(), db, segment, seedTime)
			if err != nil || len(users) != 0 {
				t.Errorf("literal city %q: got %d users, error %v; want zero users and no error", tc.city, len(users), err)
			}
			var city string
			if err := db.QueryRowContext(t.Context(), `SELECT city FROM users WHERE id='control'`).Scan(&city); err != nil || city != "İstanbul" {
				t.Fatalf("control row changed or missing: city %q, error %v", city, err)
			}
		})
	}
}

type recordingQueryer struct {
	Queryer
	query string
	args  []any
	calls int
}

func (q *recordingQueryer) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	q.query, q.args = query, args
	q.calls++
	return q.Queryer.QueryContext(ctx, query, args...)
}

func TestMatchingUsersBindsCityAndWindow(t *testing.T) {
	const city = "marker-city-for-binding-test"
	const event = "cart_add"
	const days = 4
	at := time.Date(2026, time.January, 31, 12, 0, 0, 0, time.UTC)
	q := &recordingQueryer{Queryer: testdb.Connect(t, testdb.New(t))}
	segment := Segment{Conditions: []Condition{
		{Field: "city", Op: "eq", Values: []string{city}},
		{Event: event, Op: "exists", Window: &Window{Type: "last_days", Days: days}},
	}}
	if _, err := MatchingUsers(t.Context(), q, segment, at); err != nil {
		t.Fatal(err)
	}
	if q.calls != 1 {
		t.Fatalf("got %d queries, want one", q.calls)
	}
	if strings.Contains(q.query, city) || strings.Contains(q.query, event) {
		t.Errorf("segment value leaked into SQL text: %s", q.query)
	}
	// The day count equals a legitimate placeholder number in this query.
	withoutPlaceholders := regexp.MustCompile(`\$[0-9]+`).ReplaceAllString(q.query, "")
	if regexp.MustCompile(`\b` + strconv.Itoa(days) + `\b`).MatchString(withoutPlaceholders) {
		t.Errorf("window day count leaked into SQL text: %s", q.query)
	}
	want := []any{city, event, at.AddDate(0, 0, -days), at}
	if !reflect.DeepEqual(q.args, want) {
		t.Errorf("query args = %#v, want %#v", q.args, want)
	}
}
