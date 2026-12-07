package approval

import "context"

func (h *Handler) save(ctx context.Context, id string, snapshot Snapshot) error {
	_, err := h.db.ExecContext(ctx, `
		INSERT INTO approvals (id, city, lookback_days, sms, email_subject, email_body)
		VALUES ($1, $2, $3, $4, $5, $6)`, id, snapshot.Segment.City, snapshot.Segment.LookbackDays,
		snapshot.Draft.SMS, snapshot.Draft.EmailSubject, snapshot.Draft.EmailBody)
	return err
}

func (h *Handler) Get(ctx context.Context, id string) (Snapshot, error) {
	var snapshot Snapshot
	err := h.db.QueryRowContext(ctx, `
		SELECT city, lookback_days, sms, email_subject, email_body FROM approvals WHERE id = $1`, id).
		Scan(&snapshot.Segment.City, &snapshot.Segment.LookbackDays, &snapshot.Draft.SMS,
			&snapshot.Draft.EmailSubject, &snapshot.Draft.EmailBody)
	return snapshot, err
}
