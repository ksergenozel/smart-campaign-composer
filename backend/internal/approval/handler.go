package approval

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/campaignhttp"
	"smart-campaign-composer/backend/internal/draft"
)

type Snapshot struct {
	Segment audience.Segment `json:"segment"`
	Draft   draft.Draft      `json:"draft"`
}

type Handler struct {
	mu      sync.RWMutex
	records map[string]Snapshot
}

func NewHandler() *Handler { return &Handler{records: make(map[string]Snapshot)} }

func (h *Handler) Get(id string) (Snapshot, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	snapshot, ok := h.records[id]
	return snapshot, ok
}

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
	if err != nil || !snapshot.Segment.Valid() || !snapshot.Draft.Valid() {
		campaignhttp.WriteError(w, http.StatusBadRequest, invalid)
		return
	}

	id := rand.Text()
	h.mu.Lock()
	h.records[id] = snapshot
	h.mu.Unlock()
	campaignhttp.WriteJSON(w, http.StatusCreated, map[string]string{"approval_id": id})
}
