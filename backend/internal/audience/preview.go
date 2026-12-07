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
	City          string
	AddedToCartAt time.Time
	PurchasedAt   time.Time
}

type segment struct {
	City         string `json:"city"`
	LookbackDays int    `json:"lookback_days"`
}

func NewHandler(generate func(context.Context, string) ([]byte, error), users []User, now func() time.Time) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		brief := campaignhttp.ReadBrief(w, r)
		if brief == "" {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Enter a valid campaign brief.")
			return
		}

		raw, err := generate(r.Context(), brief)
		var rule segment
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err != nil || decoder.Decode(&rule) != nil || decoder.Decode(new(any)) != io.EOF ||
			strings.TrimSpace(rule.City) == "" || rule.LookbackDays < 1 || rule.LookbackDays > 365 {
			campaignhttp.WriteError(w, http.StatusBadGateway, "Could not generate a supported segment.")
			return
		}
		rule.City = strings.TrimSpace(rule.City)
		end := now().UTC()
		start := end.AddDate(0, 0, -rule.LookbackDays)
		inWindow := func(at time.Time) bool { return !at.IsZero() && !at.Before(start) && !at.After(end) }
		count := 0
		for _, user := range users {
			if strings.EqualFold(user.City, rule.City) && inWindow(user.AddedToCartAt) && !inWindow(user.PurchasedAt) {
				count++
			}
		}
		campaignhttp.WriteJSON(w, http.StatusOK, struct {
			Segment    segment `json:"segment"`
			MatchCount int     `json:"match_count"`
		}{rule, count})
	})
}
