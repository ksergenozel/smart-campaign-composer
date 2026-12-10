package approval

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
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

type Handler struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewHandler(logger *slog.Logger, db *sql.DB) *Handler {
	return &Handler{db: db, logger: logger}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.validate(w, r, false)
}

func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	h.validate(w, r, true)
}

func (h *Handler) validate(w http.ResponseWriter, r *http.Request, checkOnly bool) {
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
	if err != nil || strings.TrimSpace(input.PreviewID) == "" || !input.LocalizedContent.validRouting() {
		campaignhttp.WriteError(w, http.StatusBadRequest, invalid)
		return
	}

	for i := range input.Drafts {
		item := &input.Drafts[i]
		item.Draft = item.Draft.ForChannels(input.Channels)
		field := item.Draft.InvalidTemplateField(input.Channels)
		code := "invalid_template"
		if field == "" {
			field = item.Draft.AttachedNameField()
			code = "name_placeholder_boundary"
		}
		if field != "" {
			campaignhttp.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"code": code, "field": field, "language": item.Language, "variant": item.Variant,
			})
			return
		}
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
	users = input.LocalizedContent.SelectedRecipients(users)
	if code := audience.ChannelCountErrorCode(preview.CheckChannelCounts(users)); code != "" {
		campaignhttp.WriteJSON(w, http.StatusConflict, map[string]string{"code": code})
		return
	}
	routes, err := input.Routing.routes(users)
	if errors.Is(err, ErrLanguageRouting) {
		campaignhttp.WriteJSON(w, http.StatusConflict, map[string]string{"code": "language_routing_required"})
		return
	}
	var byDraft map[string]Lengths
	if checkOnly {
		byDraft = make(map[string]Lengths)
	}
	lengths, err := input.LocalizedContent.validateMessages(users, byDraft)
	if code := PersonalizationErrorCode(err); code != "" {
		var issue *fieldIssue
		errors.As(err, &issue)
		campaignhttp.WriteJSON(w, http.StatusUnprocessableEntity, struct {
			Code    string             `json:"code"`
			ByDraft map[string]Lengths `json:"lengths_by_draft,omitempty"`
			*fieldIssue
			Lengths
		}{code, byDraft, issue, lengths})
		return
	}
	if err != nil {
		campaignhttp.WriteError(w, http.StatusBadRequest, invalid)
		return
	}

	if checkOnly {
		campaignhttp.WriteJSON(w, http.StatusOK, struct {
			ByDraft map[string]Lengths `json:"lengths_by_draft"`
			Lengths
		}{byDraft, lengths})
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
	h.logger.InfoContext(ctx, "approval_created", "approval_id", id, "campaign_id", input.CampaignID, "draft_count", len(input.Drafts))
	campaignhttp.WriteJSON(w, http.StatusCreated, struct {
		ID      string          `json:"approval_id"`
		Routes  []LanguageRoute `json:"language_routes"`
		Version int             `json:"campaign_version,omitempty"`
		Lengths
	}{id, routes, version, lengths})
}
