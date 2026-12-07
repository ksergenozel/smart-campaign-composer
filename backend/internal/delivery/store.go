package delivery

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"

	"smart-campaign-composer/backend/internal/audience"
)

func (h *Handler) enqueue(ctx context.Context, approvalID string, segment audience.Segment) (Status, error) {
	tx, err := h.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Status{}, err
	}
	defer tx.Rollback()

	var result Status
	err = tx.QueryRowContext(ctx, `
		INSERT INTO deliveries (id, approval_id) VALUES ($1, $2)
		ON CONFLICT (approval_id) DO NOTHING RETURNING id`, rand.Text(), approvalID).Scan(&result.DeliveryID)
	if errors.Is(err, sql.ErrNoRows) {
		// The conflicting transaction committed the delivery and all its jobs together.
		if err := tx.QueryRowContext(ctx, `SELECT id FROM deliveries WHERE approval_id = $1`, approvalID).Scan(&result.DeliveryID); err != nil {
			return Status{}, err
		}
		if err := tx.Commit(); err != nil {
			return Status{}, err
		}
		return h.readStatus(ctx, result.DeliveryID)
	}
	if err != nil {
		return Status{}, err
	}

	now := h.now()
	for _, user := range h.users {
		if !segment.Matches(user, now) {
			continue
		}
		add := func(channel string) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO delivery_jobs (delivery_id, recipient_id, channel) VALUES ($1, $2, $3)`, result.DeliveryID, user.ID, channel)
			if err == nil {
				result.Queued++
			}
			return err
		}
		if user.SMSConsent {
			if err := add("sms"); err != nil {
				return Status{}, err
			}
		}
		if user.EmailConsent {
			if err := add("email"); err != nil {
				return Status{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return Status{}, err
	}
	return result, nil
}

func (h *Handler) readStatus(ctx context.Context, id string) (Status, error) {
	var result Status
	err := h.db.QueryRowContext(ctx, `
		SELECT d.id,
		       count(*) FILTER (WHERE j.status IN ('queued', 'processing')),
		       count(*) FILTER (WHERE j.status = 'sent'),
		       count(*) FILTER (WHERE j.status IN ('failed', 'uncertain')),
		       count(*) FILTER (WHERE j.status = 'skipped')
		FROM deliveries d LEFT JOIN delivery_jobs j ON j.delivery_id = d.id
		WHERE d.id = $1 GROUP BY d.id`, id).
		Scan(&result.DeliveryID, &result.Queued, &result.Sent, &result.Failed, &result.Skipped)
	return result, err
}

func (h *Handler) acceptedStatus(ctx context.Context, msg Message) (string, error) {
	var state string
	err := h.db.QueryRowContext(ctx, `
		SELECT CASE WHEN EXISTS (SELECT 1 FROM provider_receipts WHERE job_id = $1) THEN 'sent'
		WHEN EXISTS (
		    SELECT 1 FROM delivery_jobs j
		    JOIN deliveries d ON d.id = j.delivery_id
		    JOIN approvals a ON a.id = d.approval_id
		    LEFT JOIN provider_receipts r ON r.job_id = j.id
		    WHERE j.id <> $1 AND j.recipient_id = $2 AND j.channel = $3
		      AND (j.status = 'sent' OR r.job_id IS NOT NULL)
		      AND CASE WHEN j.channel = 'email'
		          THEN a.email_subject COLLATE "C" = $4 AND a.email_body COLLATE "C" = $5
		          ELSE a.sms COLLATE "C" = $5 END
		) THEN 'skipped' ELSE '' END`, msg.JobID, msg.UserID, msg.Channel, msg.Subject, msg.Body).Scan(&state)
	return state, err
}

func (h *Handler) Recover(ctx context.Context) error {
	// shortcut: startup assumes a single worker; use leases if workers are scaled out.
	_, err := h.db.ExecContext(ctx, `UPDATE delivery_jobs SET status = 'uncertain' WHERE status = 'processing'`)
	return err
}

func (h *Handler) claim(ctx context.Context) (Message, error) {
	var msg Message
	err := h.db.QueryRowContext(ctx, `
		WITH picked AS (
		    SELECT id FROM delivery_jobs WHERE status = 'queued' ORDER BY id LIMIT 1 FOR UPDATE
		)
		UPDATE delivery_jobs j SET status = 'processing'
		FROM picked, deliveries d JOIN approvals a ON a.id = d.approval_id
		WHERE j.id = picked.id AND d.id = j.delivery_id
		RETURNING j.id, j.recipient_id, j.channel,
		          CASE j.channel WHEN 'email' THEN a.email_subject ELSE '' END,
		          CASE j.channel WHEN 'email' THEN a.email_body ELSE a.sms END`).
		Scan(&msg.JobID, &msg.UserID, &msg.Channel, &msg.Subject, &msg.Body)
	return msg, err
}
