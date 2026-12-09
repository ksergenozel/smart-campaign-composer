package delivery

import (
	"context"
	"net/http"
	"time"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

type JobCounts struct {
	Queued     int `json:"queued"`
	Processing int `json:"processing"`
	Retrying   int `json:"retrying"`
	Sent       int `json:"sent"`
	Failed     int `json:"failed"`
	Uncertain  int `json:"uncertain"`
	Skipped    int `json:"skipped"`
}

func (c *JobCounts) destinations() []any {
	return []any{&c.Queued, &c.Processing, &c.Retrying, &c.Sent, &c.Failed, &c.Uncertain, &c.Skipped}
}

func (c *JobCounts) add(other JobCounts) {
	c.Queued += other.Queued
	c.Processing += other.Processing
	c.Retrying += other.Retrying
	c.Sent += other.Sent
	c.Failed += other.Failed
	c.Uncertain += other.Uncertain
	c.Skipped += other.Skipped
}

const jobCountColumns = `
	count(*) FILTER (WHERE j.status = 'queued' AND j.attempts = 0),
	count(*) FILTER (WHERE j.status = 'processing'),
	count(*) FILTER (WHERE j.status = 'queued' AND j.attempts > 0),
	count(*) FILTER (WHERE j.status = 'sent'),
	count(*) FILTER (WHERE j.status = 'failed'),
	count(*) FILTER (WHERE j.status = 'uncertain'),
	count(*) FILTER (WHERE j.status = 'skipped')`

type VariantCounts struct {
	A JobCounts `json:"A"`
	B JobCounts `json:"B"`
}

func (v *VariantCounts) get(variant string) *JobCounts {
	if variant == "A" {
		return &v.A
	}
	return &v.B
}

type channelMetrics struct {
	JobCounts
	ReservedAttempts int64 `json:"reserved_attempts"`
}

func (h *Handler) workerStalled() bool {
	cutoff := time.Now().Add(-10 * time.Second).UnixNano()
	return h.smsHeartbeat.Load() < cutoff || h.emailHeartbeat.Load() < cutoff
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if err := h.db.PingContext(ctx); err != nil {
		writeUnavailable(w)
		return
	}
	if h.workerStalled() {
		campaignhttp.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "worker_stalled"})
		return
	}
	campaignhttp.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) metrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	rows, err := h.db.QueryContext(ctx, `SELECT j.channel, `+jobCountColumns+`, COALESCE(sum(j.attempts), 0)
		FROM delivery_jobs j GROUP BY j.channel`)
	if err != nil {
		writeUnavailable(w)
		return
	}
	defer rows.Close()
	result := map[string]channelMetrics{"sms": {}, "email": {}}
	for rows.Next() {
		var channel string
		var metrics channelMetrics
		columns := append([]any{&channel}, metrics.destinations()...)
		if err := rows.Scan(append(columns, &metrics.ReservedAttempts)...); err != nil {
			writeUnavailable(w)
			return
		}
		result[channel] = metrics
	}
	if rows.Err() != nil {
		writeUnavailable(w)
		return
	}
	campaignhttp.WriteJSON(w, http.StatusOK, result)
}

func writeUnavailable(w http.ResponseWriter) {
	campaignhttp.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
}
