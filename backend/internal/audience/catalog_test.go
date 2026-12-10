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

	"smart-campaign-composer/backend/internal/storage"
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
		var phones, uniquePhones, syntheticPhones int
		if err := db.QueryRowContext(t.Context(), `SELECT count(phone), count(DISTINCT phone), count(*) FILTER (WHERE phone ~ '^demo-sms:[0-9]{4}$') FROM users`).Scan(&phones, &uniquePhones, &syntheticPhones); err != nil {
			t.Fatal(err)
		}
		if phones != 2994 || uniquePhones != phones || syntheticPhones != phones {
			t.Fatalf("want 2994 distinct non-routable phones, got %d phones, %d distinct, %d non-routable", phones, uniquePhones, syntheticPhones)
		}
		if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM events`).Scan(&events); err != nil {
			t.Fatal(err)
		}
		counts = append(counts, events)
		if original.IsZero() {
			if _, err := db.ExecContext(t.Context(), `UPDATE users SET city='Bursa' WHERE id='seed-460'`); err != nil {
				t.Fatal(err)
			}
		}
		var city string
		if err := db.QueryRowContext(t.Context(), `SELECT city FROM users WHERE id='seed-460'`).Scan(&city); err != nil || city != "Bursa" {
			t.Fatalf("seed must not move existing users: %q (%v)", city, err)
		}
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

func TestSeedPhoneMigrationPreservesHistory(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	if _, err := db.ExecContext(t.Context(), `
		DELETE FROM schema_migrations WHERE version=12;
		INSERT INTO users(id,first_name,city,phone,sms_opt_in) VALUES
		('seed-221','A','Kocaeli','+12025550121',true),
		('seed-321','B','Kocaeli','+12025550121',false),
		('seed-222','C','Kocaeli',NULL,false),
		('seed-223','D','Kocaeli','local-override',true),
		('seed-case-edge','E','İstanbul','+12025550101',true),
		('seed-case-bought','F','İstanbul','+12025550103',true),
		('custom','G','Kocaeli','+12025550121',true);
		INSERT INTO events(id,user_id,type,occurred_at) VALUES ('old-event','seed-221','cart_add','2026-01-01T00:00:00Z');
		INSERT INTO audience_previews(id,segment,reference_at) VALUES ('old-preview','{}','2026-01-02T00:00:00Z');
		INSERT INTO approvals(id,city,lookback_days,sms,email_subject,email_body,preview_id) VALUES ('old-approval','Kocaeli',30,'Hi','Subject','Body','old-preview');
		INSERT INTO deliveries(id,approval_id) VALUES ('old-delivery','old-approval');
		INSERT INTO delivery_jobs(delivery_id,recipient_id,channel,status,attempts,subject,body) VALUES ('old-delivery','seed-221','sms','sent',1,'','Hi');
		INSERT INTO provider_receipts(job_id) SELECT id FROM delivery_jobs WHERE delivery_id='old-delivery'`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := storage.Migrate(t.Context(), db); err != nil {
			t.Fatal(err)
		}
		var updated, untouched, history int
		if err := db.QueryRowContext(t.Context(), `SELECT
			(SELECT count(*) FROM users WHERE (id,phone,sms_opt_in) IN
			(('seed-221','demo-sms:0221',true),('seed-321','demo-sms:0321',false),
			 ('seed-case-edge','demo-sms:2993',true),('seed-case-bought','demo-sms:2994',true))),
			(SELECT count(*) FROM users WHERE (id='seed-222' AND phone IS NULL) OR (id='seed-223' AND phone='local-override') OR (id='custom' AND phone='+12025550121')),
			(SELECT count(*) FROM provider_receipts r JOIN delivery_jobs j ON j.id=r.job_id JOIN deliveries d ON d.id=j.delivery_id
			 JOIN approvals a ON a.id=d.approval_id JOIN audience_previews p ON p.id=a.preview_id JOIN events e ON e.user_id=j.recipient_id
			 WHERE j.recipient_id='seed-221' AND j.attempts=1 AND j.status='sent' AND a.sms='Hi' AND p.id='old-preview' AND e.id='old-event')`).Scan(&updated, &untouched, &history); err != nil {
			t.Fatal(err)
		}
		if updated != 4 || untouched != 3 || history != 1 {
			t.Fatalf("want 4 updated, 3 untouched and 1 preserved receipt; got %d/%d/%d", updated, untouched, history)
		}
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
				if !errors.Is(err, ErrClarify) || len(raw.Segment) != 0 {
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
			got, err := ParseSegment(raw.Segment)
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
	if raw, err := GenerateCatalogSegment(context.Background(), "Bütün müşteriler, bugün"); !errors.Is(err, ErrClarify) || len(raw.Segment) != 0 {
		t.Fatalf("unknown brief unexpectedly got %s (%v)", raw, err)
	}
}

func TestSegmentValidationGivesSafeRepairReasons(t *testing.T) {
	for _, tc := range []struct{ raw, reason string }{
		{`{"PRIVATE_MODEL_TEXT":"Never repeat this"}`, "Return exactly one JSON object with supported conditions."},
		{`{"conditions":[]}`, "Use 1 to 16 conditions."},
		{`{"conditions":[{"field":"city","op":"PRIVATE_MODEL_TEXT","values":["Ankara"]}]}`, "Condition 1: city requires eq with one value or in with 1 to 32 values."},
		{`{"conditions":[{"field":"city","op":"eq","values":[" "]}]}`, "Condition 1: city values must be nonblank and at most 120 bytes, with no NUL."},
		{`{"conditions":[{"field":"city","op":"eq","values":["Ankara"]},{"event":"purchase","op":"not_exists","window":{"type":"last_days","days":366}}]}`, "Condition 2: days must be between 1 and 365."},
	} {
		if _, err := ParseSegment([]byte(tc.raw)); err == nil || err.Error() != tc.reason {
			t.Errorf("wanted safe repair reason %q, got %v", tc.reason, err)
		}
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
