package campaignhttp

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func ReadBrief(w http.ResponseWriter, r *http.Request) string {
	var request struct {
		Brief string `json:"brief"`
	}
	if !ReadBriefRequest(w, r, &request) {
		return ""
	}
	return strings.TrimSpace(request.Brief)
}

func ReadBriefRequest(w http.ResponseWriter, r *http.Request, request any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
	return err == nil && json.Unmarshal(body, request) == nil
}

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}
