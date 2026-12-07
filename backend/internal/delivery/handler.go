package delivery

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/campaignhttp"
)

type Message struct {
	UserID, Channel, Subject, Body string
}

type Status struct {
	DeliveryID string `json:"delivery_id"`
	Queued     int    `json:"queued"`
	Sent       int    `json:"sent"`
	Failed     int    `json:"failed"`
}

type job struct {
	deliveryID string
	message    Message
}

type Handler struct {
	approvals *approval.Handler
	users     []audience.User
	now       func() time.Time
	send      func(context.Context, Message) error

	mu         sync.Mutex
	byApproval map[string]string
	statuses   map[string]Status
	jobs       []job
	wake       chan struct{}
}

func NewHandler(approvals *approval.Handler, users []audience.User, now func() time.Time, send func(context.Context, Message) error) *Handler {
	return &Handler{
		approvals: approvals, users: users, now: now, send: send,
		byApproval: make(map[string]string), statuses: make(map[string]Status), wake: make(chan struct{}, 1),
	}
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
	snapshot, ok := h.approvals.Get(input.ApprovalID)
	if !ok {
		campaignhttp.WriteError(w, http.StatusNotFound, "Approval not found.")
		return
	}
	result := h.enqueue(input.ApprovalID, snapshot)
	campaignhttp.WriteJSON(w, http.StatusAccepted, result)
}

func (h *Handler) enqueue(approvalID string, snapshot approval.Snapshot) Status {
	h.mu.Lock()
	defer h.mu.Unlock()
	if id, ok := h.byApproval[approvalID]; ok {
		return h.statuses[id]
	}
	id := rand.Text()
	result := Status{DeliveryID: id}
	add := func(message Message) {
		h.jobs = append(h.jobs, job{id, message})
		result.Queued++
	}
	now := h.now()
	for _, user := range h.users {
		if !snapshot.Segment.Matches(user, now) {
			continue
		}
		if user.SMSConsent {
			add(Message{UserID: user.ID, Channel: "sms", Body: snapshot.Draft.SMS})
		}
		if user.EmailConsent {
			add(Message{UserID: user.ID, Channel: "email", Subject: snapshot.Draft.EmailSubject, Body: snapshot.Draft.EmailBody})
		}
	}
	h.byApproval[approvalID] = id
	h.statuses[id] = result
	if result.Queued > 0 {
		select {
		case h.wake <- struct{}{}:
		default:
		}
	}
	return result
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	result, ok := h.statuses[r.PathValue("id")]
	h.mu.Unlock()
	if !ok {
		campaignhttp.WriteError(w, http.StatusNotFound, "Delivery not found.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	campaignhttp.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) Run(ctx context.Context) {
	// shortcut: jobs are kept in process until the durable queue is added.
	for ctx.Err() == nil {
		h.mu.Lock()
		if len(h.jobs) == 0 {
			h.mu.Unlock()
			select {
			case <-ctx.Done():
				return
			case <-h.wake:
			}
			continue
		}
		next := h.jobs[0]
		h.jobs[0] = job{}
		h.jobs = h.jobs[1:]
		if len(h.jobs) == 0 {
			h.jobs = nil
		}
		h.mu.Unlock()

		err := h.send(ctx, next.message)
		h.mu.Lock()
		result := h.statuses[next.deliveryID]
		result.Queued--
		if err != nil {
			result.Failed++
		} else {
			result.Sent++
		}
		h.statuses[next.deliveryID] = result
		h.mu.Unlock()
	}
}
