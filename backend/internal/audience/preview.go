package audience

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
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

type ChannelCounts struct {
	SMS   int `json:"sms_eligible_count"`
	Email int `json:"email_eligible_count"`
}

type LanguageCount struct {
	Language *string `json:"language"`
	ChannelCounts
}

func CountByLanguage(recipients []Recipient) []LanguageCount {
	counts := make(map[string]*LanguageCount)
	for _, recipient := range recipients {
		if !recipient.SMS && !recipient.Email {
			continue
		}
		language := recipient.Language
		count := counts[language]
		if count == nil {
			count = &LanguageCount{}
			if language != "" {
				count.Language = &language
			}
			counts[language] = count
		}
		if recipient.SMS {
			count.SMS++
		}
		if recipient.Email {
			count.Email++
		}
	}
	keys := make([]string, 0, len(counts))
	for language := range counts {
		if language != "" {
			keys = append(keys, language)
		}
	}
	sort.Strings(keys)
	result := make([]LanguageCount, 0, len(counts))
	for _, language := range keys {
		result = append(result, *counts[language])
	}
	if unknown := counts[""]; unknown != nil {
		result = append(result, *unknown)
	}
	return result
}

func NewPreviewHandler(db *sql.DB, generate func(context.Context, string) ([]byte, error), now func() time.Time) http.Handler {
	return previewHandler(db, generate, now, false)
}

func NewDemoPreviewHandler(db *sql.DB, now func() time.Time) http.Handler {
	return previewHandler(db, nil, now, true)
}

func previewHandler(db *sql.DB, generate func(context.Context, string) ([]byte, error), now func() time.Time, demo bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Brief        string `json:"brief"`
			DemoAudience string `json:"demo_audience"`
		}
		if !campaignhttp.ReadBriefRequest(w, r, &input) {
			campaignhttp.WriteError(w, 400, "Enter a valid campaign brief.")
			return
		}
		brief := strings.TrimSpace(input.Brief)
		if brief == "" {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Enter a valid campaign brief.")
			return
		}
		at := now().UTC().Truncate(time.Microsecond)
		ctx := r.Context()
		var raw []byte
		var err error
		if demo {
			var city string
			switch input.DemoAudience {
			case "", "turkish":
				city = "Eskişehir"
			case "mixed":
				city = "Kocaeli"
			default:
				campaignhttp.WriteError(w, 400, "Unknown demo audience.")
				return
			}
			raw, err = json.Marshal(Segment{Conditions: []Condition{{Field: "city", Op: "eq", Values: []string{city}}}})
		} else {
			raw, err = generate(ctx, brief)
		}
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
			Count int `json:"match_count"`
			ChannelCounts
			Languages []LanguageCount `json:"language_counts"`
			Source    string          `json:"source,omitempty"`
		}{Preview: preview, Count: len(recipients)}
		if demo {
			result.Source = "demo"
		}
		result.Languages = CountByLanguage(recipients)
		for _, language := range result.Languages {
			result.SMS += language.SMS
			result.Email += language.Email
		}
		campaignhttp.WriteJSON(w, http.StatusOK, result)
	})
}
