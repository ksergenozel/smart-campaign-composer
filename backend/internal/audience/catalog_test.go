package audience

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/testdb"
)

var seedTime = time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)

func TestSeedIsRepeatable(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	var counts []int
	var original time.Time
	for _, at := range []time.Time{seedTime, seedTime.Add(72 * time.Hour)} {
		if err := Seed(t.Context(), db, at); err != nil {
			t.Fatal(err)
		}
		var users, events, consents, fabricated int
		if err := db.QueryRowContext(t.Context(), `SELECT count(*), count(DISTINCT (sms_opt_in,email_opt_in)), count(*) FILTER (WHERE email IS NULL OR email LIKE '%@example.invalid') FROM users`).Scan(&users, &consents, &fabricated); err != nil {
			t.Fatal(err)
		}
		if users != 3000 || consents != 4 || fabricated != users {
			t.Fatalf("unexpected seeded users: %d users, %d consent combinations, %d synthetic emails", users, consents, fabricated)
		}
		if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM events`).Scan(&events); err != nil {
			t.Fatal(err)
		}
		counts = append(counts, events)
		var edge time.Time
		if err := db.QueryRowContext(t.Context(), `SELECT occurred_at FROM events WHERE user_id='seed-case-edge'`).Scan(&edge); err != nil {
			t.Fatal(err)
		}
		if original.IsZero() {
			original = edge
		} else if !edge.Equal(original) {
			t.Fatalf("seed moved old timestamp: %s to %s", original, edge)
		}
	}
	if counts[0] < 8 || counts[0] != counts[1] {
		t.Fatalf("unexpected event counts %v", counts)
	}
}

func TestBriefCatalogAgainstPostgres(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if err := Seed(t.Context(), db, seedTime); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/briefs.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		ID      string          `json:"id"`
		Brief   string          `json:"brief"`
		Outcome string          `json:"expected_outcome"`
		Segment json.RawMessage `json:"expected_segment"`
		Users   []string        `json:"expected_users"`
	}
	if err := json.Unmarshal(data, &fixtures); err != nil || len(fixtures) < 8 {
		t.Fatalf("incomplete catalog: %d (%v)", len(fixtures), err)
	}
	for _, f := range fixtures {
		t.Run(f.ID, func(t *testing.T) {
			raw, err := GenerateCatalogSegment(t.Context(), f.Brief)
			if f.Outcome == "clarify" {
				if !errors.Is(err, ErrClarify) || len(raw) != 0 {
					t.Fatalf("want clarification without segment, got %s (%v)", raw, err)
				}
				return
			}
			if f.Outcome != "accepted" || err != nil {
				t.Fatalf("expected accepted fixture: %s (%v)", f.Outcome, err)
			}
			want, err := ParseSegment(f.Segment)
			if err != nil {
				t.Fatal(err)
			}
			got, err := ParseSegment(raw)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("wrong rules: %+v (%v)", got, err)
			}
			recipients, err := MatchingUsers(t.Context(), db, got, seedTime)
			if err != nil {
				t.Fatal(err)
			}
			ids := make([]string, 0, len(recipients))
			for _, recipient := range recipients {
				ids = append(ids, recipient.ID)
			}
			sort.Strings(ids)
			if !reflect.DeepEqual(ids, f.Users) {
				t.Fatalf("got %v, want %v", ids, f.Users)
			}
		})
	}
	if raw, err := GenerateCatalogSegment(context.Background(), "Bütün müşteriler, bugün"); !errors.Is(err, ErrClarify) || len(raw) != 0 {
		t.Fatalf("unknown brief unexpectedly got %s (%v)", raw, err)
	}
}

func TestRulesRejectUnsupportedConditions(t *testing.T) {
	for _, candidate := range []string{
		`{`, `{}`, `{"conditions":[]}`, `{"conditions":[null]}`, `{"conditions":[{"field":"city","op":"eq","values":["A","B"]}]}`,
		`{"conditions":[{"field":"city","op":"not_in","values":["Ankara"]}]}`,
		`{"conditions":[{"field":"city","op":"in","values":[" "]}]}`,
		`{"conditions":[{"event":"purchase","op":"exists","window":{"type":"last_days","days":366}}]}`,
		`{"conditions":[{"event":"purchase","op":"exists","window":{"type":"last_month","days":30}}]}`,
		`{"conditions":[{"event":"login","op":"exists","window":{"type":"last_days","days":1}}]}`,
		`{"conditions":[{"field":"city","op":"eq","values":["Ankara"]}],"join":"or"}`,
		`{"conditions":[{"field":"city","op":"eq","values":["Ankara"],"event":"purchase"}]}`,
		`{"conditions":[{"field":"city","op":"eq","values":["Ankara"]}]}{}`,
	} {
		if _, err := ParseSegment([]byte(candidate)); err == nil {
			t.Errorf("accepted %s", candidate)
		}
	}
}
