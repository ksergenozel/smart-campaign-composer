package delivery

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/campaignhttp"
)

type Message struct {
	JobID                          int64
	UserID, Channel, Subject, Body string
}

type Status struct {
	DeliveryID string `json:"delivery_id"`
	Queued     int    `json:"queued"`
	Sent       int    `json:"sent"`
	Failed     int    `json:"failed"`
	Skipped    int    `json:"skipped"`
}

type Handler struct {
	db        *sql.DB
	approvals *approval.Handler
	send      func(context.Context, Message) error
}

func NewHandler(db *sql.DB, approvals *approval.Handler, send func(context.Context, Message) error) *Handler {
	return &Handler{db: db, approvals: approvals, send: send}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/deliveries", h.start)
	mux.HandleFunc("GET /api/deliveries/{id}", h.status)
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ApprovalID string `json:"approval_id"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || strings.TrimSpace(input.ApprovalID) == "" {
		campaignhttp.WriteError(w, http.StatusBadRequest, "An approval ID is required.")
		return
	}
	snapshot, err := h.approvals.Get(r.Context(), input.ApprovalID)
	if errors.Is(err, sql.ErrNoRows) {
		campaignhttp.WriteError(w, http.StatusNotFound, "Approval not found.")
		return
	}
	if err == nil {
		var result Status
		result, err = h.enqueue(r.Context(), input.ApprovalID, snapshot)
		if errors.Is(err, errFreshTemplateApproval) {
			campaignhttp.WriteJSON(w, http.StatusConflict, map[string]string{"code": "template_approval_required"})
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
	campaignhttp.WriteJSON(w, http.StatusOK, result)
}
