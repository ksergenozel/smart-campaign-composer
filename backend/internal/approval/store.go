package approval

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

var errCampaignChanged = errors.New("campaign changed")

func (h *Handler) save(ctx context.Context, id string, snapshot Snapshot, expectedVersion int) (int, error) {
	content, err := json.Marshal(snapshot.Content)
	if err != nil {
		return 0, err
	}
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	version := 0
	if snapshot.CampaignID != "" {
		var previewID string
		err := tx.QueryRowContext(ctx, `SELECT version,COALESCE(draft#>>'{preview,preview_id}','') FROM campaigns c
			WHERE id=$1 AND deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM deliveries WHERE approval_id=c.approval_id) FOR UPDATE`, snapshot.CampaignID).Scan(&version, &previewID)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && (version != expectedVersion || previewID != snapshot.PreviewID)) {
			return 0, errCampaignChanged
		}
		if err != nil {
			return 0, err
		}
	}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO approvals (id, preview_id, localized_content, template_validated, campaign_id)
		SELECT $1, p.id, $3, true, NULLIF($4,'') FROM audience_previews p WHERE p.id = $2
		RETURNING id`, id, snapshot.PreviewID, content, snapshot.CampaignID).Scan(&id)
	if err != nil {
		return 0, err
	}
	if snapshot.CampaignID != "" {
		if err := tx.QueryRowContext(ctx, `UPDATE campaigns SET approval_id=$2,step='approval',version=version+1,updated_at=clock_timestamp() WHERE id=$1 RETURNING version`, snapshot.CampaignID, id).Scan(&version); err != nil {
			return 0, err
		}
	}
	return version, tx.Commit()
}

func (h *Handler) Get(ctx context.Context, id string) (Snapshot, error) {
	var snapshot Snapshot
	var raw []byte
	err := h.db.QueryRowContext(ctx, `SELECT COALESCE(preview_id,''), localized_content, COALESCE(campaign_id,'') FROM approvals WHERE id = $1`, id).
		Scan(&snapshot.PreviewID, &raw, &snapshot.CampaignID)
	if err != nil || raw == nil {
		return snapshot, err
	}
	if err := json.Unmarshal(raw, &snapshot.Content); err != nil || !snapshot.Content.valid() {
		return Snapshot{}, errors.New("invalid stored localized approval")
	}
	return snapshot, nil
}
