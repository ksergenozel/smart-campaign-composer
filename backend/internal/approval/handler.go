package approval

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/campaignhttp"
)

type Snapshot struct {
	PreviewID  string
	Content    *LocalizedContent
	CampaignID string
}

type Handler struct{ db *sql.DB }

func NewHandler(db *sql.DB) *Handler { return &Handler{db: db} }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const invalid = "Enter valid content and a supported audience segment."
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10))
	decoder.DisallowUnknownFields()
	var input struct {
		PreviewID       string `json:"preview_id"`
		CampaignID      string `json:"campaign_id"`
		CampaignVersion int    `json:"campaign_version"`
		LocalizedContent
	}
	err := decoder.Decode(&input)
	if err == nil {
		err = decoder.Decode(new(any))
		if err == nil {
			err = errors.New("unexpected trailing JSON")
		} else if err == io.EOF {
			err = nil
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		campaignhttp.WriteError(w, http.StatusRequestEntityTooLarge, "Approval is too large.")
		return
	}
	if err != nil || strings.TrimSpace(input.PreviewID) == "" || !input.LocalizedContent.valid() {
		campaignhttp.WriteError(w, http.StatusBadRequest, invalid)
		return
	}

	if input.LocalizedContent.hasIdenticalVariants() {
		campaignhttp.WriteJSON(w, http.StatusBadRequest, map[string]string{"code": "identical_variants"})
		return
	}

	ctx := r.Context()
	preview, err := (audience.PreviewStore{DB: h.db}).Get(ctx, input.PreviewID)
	if errors.Is(err, sql.ErrNoRows) {
		campaignhttp.WriteError(w, http.StatusNotFound, "Audience preview not found.")
		return
	}
	if err != nil {
		campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Approval storage is unavailable.")
		return
	}
	users, err := audience.MatchingUsers(ctx, h.db, preview.Segment, preview.ReferenceAt)
	if err != nil {
		campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Approval storage is unavailable.")
		return
	}
	routes, err := input.Routing.routes(users)
	if errors.Is(err, ErrLanguageRouting) {
		campaignhttp.WriteJSON(w, http.StatusConflict, map[string]string{"code": "language_routing_required"})
		return
	}
	lengths, err := input.LocalizedContent.validateMessages(users)
	if code := PersonalizationErrorCode(err); code != "" {
		campaignhttp.WriteJSON(w, http.StatusUnprocessableEntity, struct {
			Code string `json:"code"`
			Lengths
		}{code, lengths})
		return
	}
	if err != nil {
		campaignhttp.WriteError(w, http.StatusBadRequest, invalid)
		return
	}

	id := rand.Text()
	version, err := h.save(ctx, id, Snapshot{PreviewID: input.PreviewID, Content: &input.LocalizedContent, CampaignID: input.CampaignID}, input.CampaignVersion)
	if errors.Is(err, errCampaignChanged) {
		campaignhttp.WriteJSON(w, http.StatusConflict, map[string]string{"code": "campaign_changed"})
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		campaignhttp.WriteError(w, http.StatusNotFound, "Audience preview not found.")
		return
	} else if err != nil {
		campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Approval storage is unavailable.")
		return
	}
	campaignhttp.WriteJSON(w, http.StatusCreated, struct {
		ID      string          `json:"approval_id"`
		Routes  []LanguageRoute `json:"language_routes"`
		Version int             `json:"campaign_version,omitempty"`
		Lengths
	}{id, routes, version, lengths})
}
