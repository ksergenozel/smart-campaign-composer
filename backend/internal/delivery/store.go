package delivery

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"

	"smart-campaign-composer/backend/internal/audience"
)

var errFreshPreview = errors.New("fresh audience preview required")

func (h *Handler) enqueue(ctx context.Context, approvalID, previewID string) (Status, error) {
	if previewID == "" {
		var id string
		err := h.db.QueryRowContext(ctx, `SELECT id FROM deliveries WHERE approval_id = $1`, approvalID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return Status{}, errFreshPreview
		}
		if err != nil {
			return Status{}, err
		}
		return h.readStatus(ctx, id)
	}
	preview, err := (audience.PreviewStore{DB: h.db}).Get(ctx, previewID)
	if err != nil {
		return Status{}, err
	}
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

	users, err := audience.MatchingUsers(ctx, tx, preview.Segment, preview.ReferenceAt)
	if err != nil {
		return Status{}, err
	}
	for _, user := range users {
		add := func(channel string) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO delivery_jobs (delivery_id, recipient_id, channel) VALUES ($1, $2, $3)`, result.DeliveryID, user.ID, channel)
			if err == nil {
				result.Queued++
			}
			return err
		}
		if user.SMS {
			if err := add("sms"); err != nil {
				return Status{}, err
			}
		}
		if user.Email {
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
	_, err := h.db.ExecContext(ctx, `
		UPDATE delivery_jobs j SET status = CASE
		    WHEN EXISTS (SELECT 1 FROM provider_receipts r WHERE r.job_id = j.id) THEN 'sent'
		    WHEN attempts = 0 THEN 'uncertain'
		    WHEN attempts >= 3 THEN 'failed'
		    ELSE 'queued' END
		WHERE status = 'processing'`)
	return err
}

func (h *Handler) nextJob(ctx context.Context, smsReady, emailReady bool) (Message, error) {
	var msg Message
	err := h.db.QueryRowContext(ctx, `
		SELECT j.id, j.recipient_id, j.channel,
		       CASE j.channel WHEN 'email' THEN a.email_subject ELSE '' END,
		       CASE j.channel WHEN 'email' THEN a.email_body ELSE a.sms END
		FROM delivery_jobs j JOIN deliveries d ON d.id = j.delivery_id
		JOIN approvals a ON a.id = d.approval_id
		WHERE j.status = 'queued' AND j.next_attempt_at <= clock_timestamp()
		  AND (j.channel = 'sms' AND $1 OR j.channel = 'email' AND $2)
		ORDER BY j.id LIMIT 1`, smsReady, emailReady).
		Scan(&msg.JobID, &msg.UserID, &msg.Channel, &msg.Subject, &msg.Body)
	return msg, err
}

func (h *Handler) reserveAttempt(ctx context.Context, id int64) (int, error) {
	var attempt int
	// Preserve the minimum retry delay if the process stops during the call.
	err := h.db.QueryRowContext(ctx, `
		UPDATE delivery_jobs
		SET status = 'processing', attempts = attempts + 1,
		    next_attempt_at = clock_timestamp() + (attempts + 1) * interval '1 second'
		WHERE id = $1 AND status = 'queued' AND attempts < 3 RETURNING attempts`, id).Scan(&attempt)
	return attempt, err
}

func (h *Handler) finishAttempt(ctx context.Context, id int64, state string, delay time.Duration) error {
	_, err := h.db.ExecContext(ctx, `
		UPDATE delivery_jobs SET status = $2,
		    next_attempt_at = clock_timestamp() + $3 * interval '1 microsecond'
		WHERE id = $1`, id, state, (delay + time.Microsecond - 1).Microseconds())
	return err
}
