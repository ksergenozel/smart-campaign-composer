package delivery

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/campaignhttp"
)

type Message struct {
	JobID                          int64
	Attempt                        int
	UserID, Channel, Subject, Body string
}

type Status struct {
	DeliveryID    string         `json:"delivery_id"`
	ScheduledAt   *time.Time     `json:"scheduled_at,omitempty"`
	VariantCounts *VariantCounts `json:"variant_counts,omitempty"`
	JobCounts
}

type Provider interface {
	Send(context.Context, Message) error
	Status(context.Context, int64) (bool, error)
}

type Handler struct {
	db                           *sql.DB
	approvals                    *approval.Handler
	provider                     Provider
	logger                       *slog.Logger
	smsHeartbeat, emailHeartbeat atomic.Int64
}

func NewHandler(logger *slog.Logger, db *sql.DB, approvals *approval.Handler, provider Provider) *Handler {
	return &Handler{db: db, approvals: approvals, provider: provider, logger: logger}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/deliveries", h.start)
	mux.HandleFunc("GET /api/deliveries/{id}", h.status)
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/metrics", h.metrics)
}

var scheduleFormat = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ApprovalID  string          `json:"approval_id"`
		ScheduledAt json.RawMessage `json:"scheduled_at"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || strings.TrimSpace(input.ApprovalID) == "" {
		campaignhttp.WriteError(w, http.StatusBadRequest, "An approval ID is required.")
		return
	}
	var due *time.Time
	if input.ScheduledAt != nil {
		var value string
		if json.Unmarshal(input.ScheduledAt, &value) != nil || !scheduleFormat.MatchString(value) {
			writeInvalidSchedule(w)
			return
		}
		parsed, err := time.Parse(time.RFC3339Nano, value)
		if err != nil {
			writeInvalidSchedule(w)
			return
		}
		// PostgreSQL stores microseconds; never round the requested time down.
		t := parsed.UTC().Truncate(time.Microsecond)
		if t.Before(parsed) {
			t = t.Add(time.Microsecond)
		}
		if t.Year() < 1 || t.Year() > 9999 {
			writeInvalidSchedule(w)
			return
		}
		due = &t
	}
	snapshot, err := h.approvals.Get(r.Context(), input.ApprovalID)
	if errors.Is(err, sql.ErrNoRows) {
		campaignhttp.WriteError(w, http.StatusNotFound, "Approval not found.")
		return
	}
	if err == nil {
		var result Status
		result, err = h.enqueue(r.Context(), input.ApprovalID, snapshot, due)
		if code := audience.ChannelCountErrorCode(err); code != "" {
			campaignhttp.WriteJSON(w, http.StatusConflict, map[string]string{"code": code})
			return
		}
		if errors.Is(err, errCampaignChanged) {
			campaignhttp.WriteJSON(w, http.StatusConflict, map[string]string{"code": "campaign_changed"})
			return
		}
		if errors.Is(err, errInvalidSchedule) {
			writeInvalidSchedule(w)
			return
		}
		if errors.Is(err, errFreshLanguageApproval) || errors.Is(err, approval.ErrLanguageRouting) {
			campaignhttp.WriteJSON(w, http.StatusConflict, map[string]string{"code": "language_routing_required"})
			return
		}
		if code := approval.PersonalizationErrorCode(err); code != "" {
			campaignhttp.WriteJSON(w, http.StatusUnprocessableEntity, map[string]string{"code": code})
			return
		}
		if errors.Is(err, errFreshPreview) {
			campaignhttp.WriteError(w, http.StatusConflict, "Create a new audience preview and approval.")
			return
		}
		if err == nil {
			campaignhttp.WriteJSON(w, http.StatusAccepted, result)
			return
		}
	}
	campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Delivery storage is unavailable.")
}

func writeInvalidSchedule(w http.ResponseWriter) {
	campaignhttp.WriteJSON(w, http.StatusBadRequest, map[string]string{
		"code": "invalid_schedule", "error": "Enter a future date and time with a time zone.",
	})
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	result, err := h.readStatus(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		campaignhttp.WriteError(w, http.StatusNotFound, "Delivery not found.")
		return
	}
	if err != nil {
		campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Delivery storage is unavailable.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	campaignhttp.WriteJSON(w, http.StatusOK, struct {
		Status
		WorkerStalled bool `json:"worker_stalled"`
	}{result, h.workerStalled()})
}
