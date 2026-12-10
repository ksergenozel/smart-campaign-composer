package audience

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

var ErrRepairExhausted = errors.New("audience repair exhausted")

type Segment struct {
	Conditions []Condition `json:"conditions"`
}

type Candidate struct {
	Segment           json.RawMessage
	RequestedChannels []string
}

type Preview struct {
	ID          string         `json:"preview_id"`
	Segment     Segment        `json:"segment"`
	ReferenceAt time.Time      `json:"-"`
	Baseline    *ChannelCounts `json:"-"`
}

type ChannelCounts struct {
	SMS   int `json:"sms_eligible_count"`
	Email int `json:"email_eligible_count"`
}

type LanguageCount struct {
	Language   *string `json:"language"`
	MatchCount int     `json:"match_count"`
	ChannelCounts
}

func CountByLanguage(recipients []Recipient) []LanguageCount {
	counts := make(map[string]*LanguageCount)
	for _, recipient := range recipients {
		language := recipient.Language
		count := counts[language]
		if count == nil {
			count = &LanguageCount{}
			if language != "" {
				count.Language = &language
			}
			counts[language] = count
		}
		count.MatchCount++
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

func NewPreviewHandler(logger *slog.Logger, db *sql.DB, generate func(context.Context, string) (Candidate, error), now func() time.Time) http.Handler {
	return previewHandler(logger, db, generate, now, false)
}

func NewDemoPreviewHandler(logger *slog.Logger, db *sql.DB, now func() time.Time) http.Handler {
	return previewHandler(logger, db, nil, now, true)
}

func previewHandler(logger *slog.Logger, db *sql.DB, generate func(context.Context, string) (Candidate, error), now func() time.Time, demo bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		brief := campaignhttp.ReadBrief(w, r)
		if brief == "" {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Enter a valid campaign brief.")
			return
		}
		at := now().UTC().Truncate(time.Microsecond)
		ctx := r.Context()
		var candidate Candidate
		var err error
		if demo {
			candidate, err = GenerateCatalogSegment(ctx, brief)
			if errors.Is(err, ErrClarify) {
				candidate, err = Candidate{Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["Kocaeli"]}]}`)}, nil
			}
		} else {
			candidate, err = generate(ctx, brief)
		}
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, ErrClarify) {
			campaignhttp.WriteError(w, http.StatusUnprocessableEntity, "Clarify the audience brief.")
			return
		}
		if errors.Is(err, ErrRepairExhausted) {
			campaignhttp.WriteJSON(w, http.StatusBadGateway, map[string]string{"code": "audience_repair_exhausted"})
			return
		}
		if status, code := campaignhttp.LLMFailure(err); code != "" {
			campaignhttp.WriteJSON(w, status, map[string]string{"code": code})
			return
		}
		segment, parseErr := ParseSegment(candidate.Segment)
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
		result := struct {
			Preview
			Count int `json:"match_count"`
			ChannelCounts
			Languages         []LanguageCount `json:"language_counts"`
			Source            string          `json:"source,omitempty"`
			RequestedChannels []string        `json:"requested_channels,omitempty"`
		}{Preview: preview, Count: len(recipients), RequestedChannels: candidate.RequestedChannels}
		if demo {
			result.Source = "demo"
		}
		result.Languages = CountByLanguage(recipients)
		result.ChannelCounts = countChannels(recipients)
		normalized, err := json.Marshal(segment)
		if err == nil {
			_, err = db.ExecContext(ctx, `INSERT INTO audience_previews(id,segment,reference_at,sms_eligible_count,email_eligible_count) VALUES ($1,$2,$3,$4,$5)`, preview.ID, normalized, at, result.SMS, result.Email)
		}
		if err != nil {
			campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Audience storage is unavailable.")
			return
		}
		source := "claude"
		if demo {
			source = "demo"
		}
		logger.InfoContext(ctx, "preview_created", "preview_id", preview.ID, "match_count", result.Count, "source", source)
		campaignhttp.WriteJSON(w, http.StatusOK, result)
	})
}
