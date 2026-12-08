package audience

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type PreviewStore struct{ DB *sql.DB }

func (s PreviewStore) Get(ctx context.Context, id string) (Preview, error) {
	var result Preview
	var raw []byte
	result.ID = id
	if err := s.DB.QueryRowContext(ctx, `SELECT segment,reference_at FROM audience_previews WHERE id=$1`, id).Scan(&raw, &result.ReferenceAt); err != nil {
		return Preview{}, err
	}
	segment, err := ParseSegment(raw)
	result.Segment = segment
	return result, err
}

type Queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

const (
	SMSEligibilitySQL   = `u.sms_opt_in AND COALESCE(btrim(u.phone),'') <> ''`
	EmailEligibilitySQL = `u.email_opt_in AND COALESCE(btrim(u.email),'') <> ''`
)

type Recipient struct {
	ID, FirstName, LastName string
	Language                string
	SMS, Email              bool
}

func MatchingUsers(ctx context.Context, q Queryer, segment Segment, at time.Time) ([]Recipient, error) {
	if len(segment.Conditions) == 0 {
		return nil, errInvalidSegment
	}
	args := []any{}
	bind := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	var where []string
	at = at.UTC().Truncate(time.Microsecond)
	for _, c := range segment.Conditions {
		if c.Field == "city" {
			if len(c.Values) == 0 || (c.Op != "eq" && c.Op != "in") {
				return nil, errInvalidSegment
			}
			values := make([]string, 0, len(c.Values))
			for _, v := range c.Values {
				values = append(values, bind(v))
			}
			where = append(where, "u.city IN ("+strings.Join(values, ",")+")")
			continue
		}
		if c.Window == nil || (c.Op != "exists" && c.Op != "not_exists") {
			return nil, errInvalidSegment
		}
		clause := "EXISTS (SELECT 1 FROM events e WHERE e.user_id=u.id AND e.type=" + bind(c.Event) +
			" AND e.occurred_at >= " + bind(at.AddDate(0, 0, -c.Window.Days)) + " AND e.occurred_at < " + bind(at) + ")"
		if c.Op == "not_exists" {
			clause = "NOT " + clause
		}
		where = append(where, clause)
	}
	rows, err := q.QueryContext(ctx, `SELECT u.id, u.first_name, COALESCE(u.last_name,''), COALESCE(u.preferred_language,''), `+SMSEligibilitySQL+`,
  `+EmailEligibilitySQL+` FROM users u WHERE `+strings.Join(where, " AND ")+` ORDER BY u.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []Recipient
	for rows.Next() {
		var u Recipient
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Language, &u.SMS, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}
