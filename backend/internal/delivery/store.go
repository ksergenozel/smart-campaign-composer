package delivery

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
)

var (
	errFreshPreview          = errors.New("fresh audience preview required")
	errFreshLanguageApproval = errors.New("fresh language approval required")
	errInvalidSchedule       = errors.New("scheduled time is not in the future")
	errCampaignChanged       = errors.New("campaign approval changed")
)

func (h *Handler) enqueue(ctx context.Context, approvalID string, snapshot approval.Snapshot, due *time.Time) (Status, error) {
	if snapshot.PreviewID == "" || snapshot.Content == nil {
		var id string
		err := h.db.QueryRowContext(ctx, `SELECT id FROM deliveries WHERE approval_id = $1`, approvalID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			if snapshot.PreviewID == "" {
				return Status{}, errFreshPreview
			}
			return Status{}, errFreshLanguageApproval
		}
		if err != nil {
			return Status{}, err
		}
		return h.readStatus(ctx, id)
	}
	preview, err := (audience.PreviewStore{DB: h.db}).Get(ctx, snapshot.PreviewID)
	if err != nil {
		return Status{}, err
	}
	tx, err := h.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Status{}, err
	}
	defer tx.Rollback()

	if snapshot.CampaignID != "" {
		var current string
		err := tx.QueryRowContext(ctx, `SELECT COALESCE(approval_id,'') FROM campaigns WHERE id=$1 FOR UPDATE`, snapshot.CampaignID).Scan(&current)
		if err != nil {
			return Status{}, err
		}
		if current != approvalID {
			return Status{}, errCampaignChanged
		}
	}

	result := Status{ScheduledAt: due}
	if snapshot.Content.ABTest {
		result.VariantCounts = &VariantCounts{}
	}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO deliveries (id, approval_id, scheduled_at) VALUES ($1, $2, $3)
		ON CONFLICT (approval_id) DO NOTHING RETURNING id`, rand.Text(), approvalID, due).Scan(&result.DeliveryID)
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

	if due != nil {
		var future bool
		if err := tx.QueryRowContext(ctx, `SELECT $1::timestamptz > clock_timestamp()`, due).Scan(&future); err != nil {
			return Status{}, err
		}
		if !future {
			return Status{}, errInvalidSchedule
		}
	}

	users, err := audience.MatchingUsers(ctx, tx, preview.Segment, preview.ReferenceAt)
	if err != nil {
		return Status{}, err
	}
	if err := preview.CheckChannelCounts(snapshot.Content.SelectedRecipients(users)); err != nil {
		return Status{}, err
	}
	_, err = snapshot.Content.RenderMessages(approvalID, users, func(msg approval.RenderedMessage) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO delivery_jobs (delivery_id, recipient_id, channel, subject, body, next_attempt_at, variant)
			VALUES ($1, $2, $3, $4, $5, COALESCE($6::timestamptz, now()), NULLIF($7, ''))`, result.DeliveryID, msg.RecipientID, msg.Channel, msg.Subject, msg.Body, due, msg.Variant)
		if err == nil {
			result.Queued++
			if result.VariantCounts != nil {
				result.VariantCounts.get(msg.Variant).Queued++
			}
		}
		return err
	})
	if err != nil {
		return Status{}, err
	}
	if snapshot.CampaignID != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE campaigns SET step='delivery',version=version+1,updated_at=clock_timestamp() WHERE id=$1`, snapshot.CampaignID); err != nil {
			return Status{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Status{}, err
	}
	h.logger.InfoContext(ctx, "delivery_started", "delivery_id", result.DeliveryID, "approval_id", approvalID, "queued", result.Queued, "scheduled", due != nil)
	return result, nil
}

func (h *Handler) readStatus(ctx context.Context, id string) (Status, error) {
	rows, err := h.db.QueryContext(ctx, `SELECT d.id, d.scheduled_at,
		COALESCE(a.localized_content->>'ab_test' = 'true', false), COALESCE(j.variant, ''), `+jobCountColumns+`
		FROM deliveries d JOIN approvals a ON a.id = d.approval_id
		LEFT JOIN delivery_jobs j ON j.delivery_id = d.id
		WHERE d.id = $1 GROUP BY d.id, a.id, j.variant`, id)
	if err != nil {
		return Status{}, err
	}
	defer rows.Close()
	var result Status
	for rows.Next() {
		var counts JobCounts
		var abTest bool
		var variant string
		if err := rows.Scan(append([]any{&result.DeliveryID, &result.ScheduledAt, &abTest, &variant}, counts.destinations()...)...); err != nil {
			return Status{}, err
		}
		result.JobCounts.add(counts)
		if abTest {
			if result.VariantCounts == nil {
				result.VariantCounts = &VariantCounts{}
			}
			if variant != "" {
				*result.VariantCounts.get(variant) = counts
			}
		}
	}
	if err := rows.Err(); err != nil {
		return Status{}, err
	}
	if result.DeliveryID == "" {
		return Status{}, sql.ErrNoRows
	}
	if result.ScheduledAt != nil {
		*result.ScheduledAt = result.ScheduledAt.UTC()
	}
	return result, nil
}

func (h *Handler) acceptedStatus(ctx context.Context, msg Message) (string, error) {
	var state string
	err := h.db.QueryRowContext(ctx, `
		SELECT CASE WHEN EXISTS (SELECT 1 FROM provider_receipts WHERE job_id = $1) THEN 'sent'
		WHEN EXISTS (
		    SELECT 1 FROM delivery_jobs j
		    LEFT JOIN provider_receipts r ON r.job_id = j.id
		    WHERE j.id <> $1 AND j.recipient_id = $2 AND j.channel = $3
		      AND (j.status = 'sent' OR r.job_id IS NOT NULL)
		      AND j.subject COLLATE "C" = $4 AND j.body COLLATE "C" = $5
		) THEN 'skipped' ELSE '' END`, msg.JobID, msg.UserID, msg.Channel, msg.Subject, msg.Body).Scan(&state)
	return state, err
}

func (h *Handler) providerStatus(ctx context.Context, id int64) (bool, error) {
	var accepted bool
	if err := h.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM provider_receipts WHERE job_id=$1)`, id).Scan(&accepted); err != nil || accepted {
		return accepted, err
	}
	lookup, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return h.provider.Status(lookup, id)
}

func (h *Handler) Recover(ctx context.Context) error {
	conn, err := tryWorkerLock(ctx, h.db)
	if err != nil || conn == nil {
		return err
	}
	defer releaseWorkerLock(conn)
	return h.recoverJobs(ctx)
}

func (h *Handler) recoverJobs(ctx context.Context) error {
	rows, err := h.db.QueryContext(ctx, `SELECT id, attempts FROM delivery_jobs WHERE status = 'processing'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type recoveredJob struct {
		id       int64
		attempts int
	}
	var jobs []recoveredJob
	for rows.Next() {
		var job recoveredJob
		if err := rows.Scan(&job.id, &job.attempts); err != nil {
			return err
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, job := range jobs {
		accepted, err := h.providerStatus(ctx, job.id)
		state := "queued"
		switch {
		case accepted:
			state = "sent"
		case job.attempts == 0 || (err != nil && job.attempts >= 3):
			state = "uncertain"
		case err != nil:
			return err
		case job.attempts >= 3:
			state = "failed"
		}
		if err := h.finishAttempt(ctx, job.id, state, 0, "processing", job.attempts); err != nil {
			return err
		}
	}
	return nil
}

func (h *Handler) nextJob(ctx context.Context, smsReady, emailReady bool) (Message, error) {
	var msg Message
	err := h.db.QueryRowContext(ctx, `
		SELECT j.id, j.recipient_id, j.channel, j.subject, j.body, j.attempts
		FROM delivery_jobs j
		WHERE j.status = 'queued' AND j.next_attempt_at <= clock_timestamp()
		  AND (j.channel = 'sms' AND $1 OR j.channel = 'email' AND $2)
		  AND NOT EXISTS (
		      SELECT 1 FROM delivery_channel_cooldowns c
		      WHERE c.channel = j.channel AND c.blocked_until > clock_timestamp()
		  )
		  AND NOT EXISTS (
		      SELECT 1 FROM delivery_jobs active
		      WHERE (active.status = 'processing' OR (active.status = 'queued' AND active.attempts > 0 AND active.id < j.id))
		        AND active.channel = j.channel
		        AND active.recipient_id = j.recipient_id
		        AND active.subject COLLATE "C" = j.subject AND active.body COLLATE "C" = j.body
		  )
		ORDER BY j.id LIMIT 1`, smsReady, emailReady).
		Scan(&msg.JobID, &msg.UserID, &msg.Channel, &msg.Subject, &msg.Body, &msg.Attempt)
	return msg, err
}

func (h *Handler) reserveAttempt(ctx context.Context, id int64) (int, error) {
	var attempt, attempts int
	var channel string
	// Check current eligibility in the same statement that reserves the attempt.
	err := h.db.QueryRowContext(ctx, `
		WITH candidate AS (
		    SELECT j.id, EXISTS (
		        SELECT 1 FROM users u WHERE u.id = j.recipient_id
		        AND CASE j.channel WHEN 'sms' THEN (`+audience.SMSEligibilitySQL+`)
		                           WHEN 'email' THEN (`+audience.EmailEligibilitySQL+`) END
		    ) AS eligible
		    FROM delivery_jobs j WHERE j.id = $1
		)
		UPDATE delivery_jobs j
		SET status = CASE WHEN c.eligible THEN 'processing' ELSE 'skipped' END,
		    attempts = CASE WHEN c.eligible THEN j.attempts + 1 ELSE j.attempts END,
		    next_attempt_at = CASE WHEN c.eligible THEN clock_timestamp() + (j.attempts + 1) * interval '1 second'
		                           ELSE j.next_attempt_at END
		FROM candidate c
		WHERE j.id = c.id AND j.status = 'queued' AND j.attempts < 3
		  AND NOT EXISTS (
		      SELECT 1 FROM delivery_channel_cooldowns cooldown
		      WHERE cooldown.channel = j.channel AND cooldown.blocked_until > clock_timestamp()
		  )
		RETURNING CASE WHEN c.eligible THEN j.attempts ELSE 0 END, j.attempts, j.channel`, id).Scan(&attempt, &attempts, &channel)
	if err == nil && attempt == 0 {
		h.logJobFinished(ctx, id, channel, "skipped", attempts)
	}
	return attempt, err
}

func (h *Handler) finishAttempt(ctx context.Context, id int64, state string, delay time.Duration, expectedStatus string, attempt int) error {
	var attempts int
	var channel string
	err := h.db.QueryRowContext(ctx, `
		WITH finished AS (
		    UPDATE delivery_jobs SET status = $2,
		        next_attempt_at = CASE WHEN $2 = 'queued' THEN
		            GREATEST(next_attempt_at, clock_timestamp() + $3 * interval '1 microsecond')
		        ELSE clock_timestamp() END
		    WHERE id = $1 AND status = $4 AND attempts = $5 RETURNING id, channel, attempts
		), receipt AS (
		    INSERT INTO provider_receipts (job_id) SELECT id FROM finished WHERE $2 = 'sent'
		    ON CONFLICT (job_id) DO NOTHING
		)
		SELECT channel, attempts FROM finished`, id, state, (delay+time.Microsecond-1).Microseconds(), expectedStatus, attempt).Scan(&channel, &attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // Another owner has already advanced this job.
	}
	if err == nil && state != "queued" {
		h.logJobFinished(ctx, id, channel, state, attempts)
	}
	return err
}

func (h *Handler) saveRateLimit(ctx context.Context, id int64, retryAfter time.Duration, attempt int) error {
	_, err := h.db.ExecContext(ctx, `
		WITH deadline AS (SELECT clock_timestamp() + $2 * interval '1 microsecond' AS until),
		     limited_job AS (
		         UPDATE delivery_jobs SET next_attempt_at = GREATEST(next_attempt_at, deadline.until)
		         FROM deadline WHERE id = $1 AND status = 'processing' AND attempts = $3
		         RETURNING channel, deadline.until
		     )
		INSERT INTO delivery_channel_cooldowns (channel, blocked_until)
		SELECT channel, until FROM limited_job
		ON CONFLICT (channel) DO UPDATE
		SET blocked_until = GREATEST(delivery_channel_cooldowns.blocked_until, EXCLUDED.blocked_until)`, id, (retryAfter + time.Microsecond - 1).Microseconds(), attempt)
	return err
}

func (h *Handler) logJobFinished(ctx context.Context, id int64, channel, status string, attempts int) {
	h.logger.InfoContext(ctx, "job_finished", "job_id", id, "channel", channel, "status", status, "attempts", attempts)
}
