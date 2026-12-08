package approval

import (
	"context"
	"encoding/json"
	"errors"
)

func (h *Handler) save(ctx context.Context, id string, snapshot Snapshot) error {
	content, err := json.Marshal(snapshot.Content)
	if err != nil {
		return err
	}
	return h.db.QueryRowContext(ctx, `
		INSERT INTO approvals (id, preview_id, localized_content, template_validated)
		SELECT $1, p.id, $3, true FROM audience_previews p WHERE p.id = $2
		RETURNING id`, id, snapshot.PreviewID, content).Scan(&id)
}

func (h *Handler) Get(ctx context.Context, id string) (Snapshot, error) {
	var snapshot Snapshot
	var raw []byte
	err := h.db.QueryRowContext(ctx, `SELECT COALESCE(preview_id,''), localized_content FROM approvals WHERE id = $1`, id).
		Scan(&snapshot.PreviewID, &raw)
	if err != nil || raw == nil {
		return snapshot, err
	}
	if err := json.Unmarshal(raw, &snapshot.Content); err != nil || !snapshot.Content.valid() {
		return Snapshot{}, errors.New("invalid stored localized approval")
	}
	return snapshot, nil
}
