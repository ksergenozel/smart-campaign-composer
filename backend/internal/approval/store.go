package approval

import "context"

func (h *Handler) save(ctx context.Context, id string, snapshot Snapshot) error {
	return h.db.QueryRowContext(ctx, `
		INSERT INTO approvals (id, preview_id, sms, email_subject, email_body)
		SELECT $1, p.id, $3, $4, $5 FROM audience_previews p WHERE p.id = $2
		RETURNING id`, id, snapshot.PreviewID,
		snapshot.Draft.SMS, snapshot.Draft.EmailSubject, snapshot.Draft.EmailBody).Scan(&id)
}

func (h *Handler) Get(ctx context.Context, id string) (Snapshot, error) {
	var snapshot Snapshot
	err := h.db.QueryRowContext(ctx, `
		SELECT COALESCE(preview_id,''), sms, email_subject, email_body FROM approvals WHERE id = $1`, id).
		Scan(&snapshot.PreviewID, &snapshot.Draft.SMS, &snapshot.Draft.EmailSubject, &snapshot.Draft.EmailBody)
	return snapshot, err
}
