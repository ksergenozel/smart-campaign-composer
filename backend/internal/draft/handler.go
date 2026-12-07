package draft

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

type messageDraft struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

func NewHandler(generate func(context.Context, string) ([]byte, error)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/drafts", func(w http.ResponseWriter, r *http.Request) {
		brief := campaignhttp.ReadBrief(w, r)
		if brief == "" {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Enter a valid campaign brief.")
			return
		}

		raw, err := generate(r.Context(), brief)
		var result messageDraft
		if err != nil || json.Unmarshal(raw, &result) != nil || !result.valid() {
			campaignhttp.WriteError(w, http.StatusBadGateway, "Could not generate a valid draft.")
			return
		}
		campaignhttp.WriteJSON(w, http.StatusOK, result)
	})
	return mux
}

func (d messageDraft) valid() bool {
	return strings.TrimSpace(d.SMS) != "" && utf8.RuneCountInString(d.SMS) <= 160 &&
		strings.TrimSpace(d.EmailSubject) != "" && utf8.RuneCountInString(d.EmailSubject) <= 80 &&
		strings.TrimSpace(d.EmailBody) != ""
}

func MockGenerate(context.Context, string) ([]byte, error) {
	return []byte(`{
		"sms":"Sepetindeki ürünler seni bekliyor! Alışverişini tamamla, %30 indirimden yararlan.",
		"email_subject":"Sepetindeki ürünlerde %30 indirim",
		"email_body":"Merhaba! Sepetindeki ürünleri unutma. Alışverişini tamamla ve %30 indirimden yararlan."
	}`), nil
}
