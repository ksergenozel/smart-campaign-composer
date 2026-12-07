package draft

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"
)

type messageDraft struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

func NewHandler(generate func(context.Context, string) ([]byte, error)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/drafts", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Brief string `json:"brief"`
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
		if err != nil || json.Unmarshal(body, &request) != nil || strings.TrimSpace(request.Brief) == "" {
			writeError(w, http.StatusBadRequest, "Enter a valid campaign brief.")
			return
		}

		raw, err := generate(r.Context(), strings.TrimSpace(request.Brief))
		var result messageDraft
		if err != nil || json.Unmarshal(raw, &result) != nil || !result.valid() {
			writeError(w, http.StatusBadGateway, "Could not generate a valid draft.")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	return mux
}

func (d messageDraft) valid() bool {
	return strings.TrimSpace(d.SMS) != "" && utf8.RuneCountInString(d.SMS) <= 160 &&
		strings.TrimSpace(d.EmailSubject) != "" && utf8.RuneCountInString(d.EmailSubject) <= 80 &&
		strings.TrimSpace(d.EmailBody) != ""
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func MockGenerate(context.Context, string) ([]byte, error) {
	return []byte(`{
		"sms":"Sepetindeki ürünler seni bekliyor! Alışverişini tamamla, %30 indirimden yararlan.",
		"email_subject":"Sepetindeki ürünlerde %30 indirim",
		"email_body":"Merhaba! Sepetindeki ürünleri unutma. Alışverişini tamamla ve %30 indirimden yararlan."
	}`), nil
}
