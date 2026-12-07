package audience

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

type User struct {
	ID            string
	SMSConsent    bool
	EmailConsent  bool
	City          string
	AddedToCartAt time.Time
	PurchasedAt   time.Time
}

type Segment struct {
	City         string      `json:"city,omitempty"`
	LookbackDays int         `json:"lookback_days,omitempty"`
	Conditions   []Condition `json:"conditions,omitempty"`
}

func (s Segment) Valid() bool {
	return strings.TrimSpace(s.City) != "" && s.LookbackDays >= 1 && s.LookbackDays <= 365
}

func (s Segment) Matches(user User, now time.Time) bool {
	end := now.UTC()
	start := end.AddDate(0, 0, -s.LookbackDays)
	inWindow := func(at time.Time) bool { return !at.IsZero() && !at.Before(start) && !at.After(end) }
	return strings.EqualFold(user.City, strings.TrimSpace(s.City)) && inWindow(user.AddedToCartAt) && !inWindow(user.PurchasedAt)
}

func NewHandler(generate func(context.Context, string) ([]byte, error), users []User, now func() time.Time) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		brief := campaignhttp.ReadBrief(w, r)
		if brief == "" {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Enter a valid campaign brief.")
			return
		}

		raw, err := generate(r.Context(), brief)
		var rule Segment
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err != nil || decoder.Decode(&rule) != nil || decoder.Decode(new(any)) != io.EOF ||
			!rule.Valid() {
			campaignhttp.WriteError(w, http.StatusBadGateway, "Could not generate a supported segment.")
			return
		}
		rule.City = strings.TrimSpace(rule.City)
		at := now()
		count := 0
		for _, user := range users {
			if rule.Matches(user, at) {
				count++
			}
		}
		campaignhttp.WriteJSON(w, http.StatusOK, struct {
			Segment    Segment `json:"segment"`
			MatchCount int     `json:"match_count"`
		}{rule, count})
	})
}
