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
	"smart-campaign-composer/backend/internal/draft"
)

type Snapshot struct {
	PreviewID         string      `json:"preview_id"`
	Draft             draft.Draft `json:"draft"`
	TemplateValidated bool        `json:"-"`
}

type Handler struct{ db *sql.DB }

func NewHandler(db *sql.DB) *Handler { return &Handler{db: db} }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const invalid = "Enter valid content and a supported audience segment."
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10))
	decoder.DisallowUnknownFields()
	var snapshot Snapshot
	err := decoder.Decode(&snapshot)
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
	if err != nil || strings.TrimSpace(snapshot.PreviewID) == "" || !snapshot.Draft.ValidTemplate() {
		campaignhttp.WriteError(w, http.StatusBadRequest, invalid)
		return
	}

	ctx := r.Context()
	preview, err := (audience.PreviewStore{DB: h.db}).Get(ctx, snapshot.PreviewID)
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
	lengths, err := RenderMessages(snapshot.Draft, users, nil)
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
	if err := h.save(ctx, id, snapshot); errors.Is(err, sql.ErrNoRows) {
		campaignhttp.WriteError(w, http.StatusNotFound, "Audience preview not found.")
		return
	} else if err != nil {
		campaignhttp.WriteError(w, http.StatusServiceUnavailable, "Approval storage is unavailable.")
		return
	}
	campaignhttp.WriteJSON(w, http.StatusCreated, struct {
		ID string `json:"approval_id"`
		Lengths
	}{id, lengths})
}
