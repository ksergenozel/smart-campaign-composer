package audience

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

type Segment struct {
	Conditions []Condition `json:"conditions"`
}

type Preview struct {
	ID          string    `json:"preview_id"`
	Segment     Segment   `json:"segment"`
	ReferenceAt time.Time `json:"-"`
}

func NewPreviewHandler(db *sql.DB, generate func(context.Context, string) ([]byte, error), now func() time.Time) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		brief := campaignhttp.ReadBrief(w, r)
		if brief == "" {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Enter a valid campaign brief.")
			return
		}
		at := now().UTC().Truncate(time.Microsecond)
		ctx := r.Context()
		raw, err := generate(ctx, brief)
		if errors.Is(err, ErrClarify) {
			campaignhttp.WriteError(w, http.StatusUnprocessableEntity, "Clarify the audience brief.")
			return
		}
		segment, parseErr := ParseSegment(raw)
		if err != nil || parseErr != nil {
			campaignhttp.WriteError(w, http.StatusBadGateway, "Could not generate a supported segment.")
			return
		}
		recipients, err := MatchingUsers(ctx, db, segment, at)
		if err != nil {
			campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Audience storage is unavailable.")
			return
		}
		preview := Preview{ID: rand.Text(), Segment: segment, ReferenceAt: at}
		normalized, err := json.Marshal(segment)
		if err == nil {
			_, err = db.ExecContext(ctx, `INSERT INTO audience_previews(id,segment,reference_at) VALUES ($1,$2,$3)`, preview.ID, normalized, at)
		}
		if err != nil {
			campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Audience storage is unavailable.")
			return
		}
		result := struct {
			Preview
			Count      int `json:"match_count"`
			SMSCount   int `json:"sms_eligible_count"`
			EmailCount int `json:"email_eligible_count"`
		}{Preview: preview, Count: len(recipients)}
		for _, recipient := range recipients {
			if recipient.SMS {
				result.SMSCount++
			}
			if recipient.Email {
				result.EmailCount++
			}
		}
		campaignhttp.WriteJSON(w, http.StatusOK, result)
	})
}
