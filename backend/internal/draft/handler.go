package draft

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

type Draft struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

func NewHandler(generate func(context.Context, string, string, string, func(field, text string) error) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/drafts", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Brief    string `json:"brief"`
			Language string `json:"language"`
			Variant  string `json:"variant"`
		}
		if !campaignhttp.ReadBriefRequest(w, r, &input) || strings.TrimSpace(input.Brief) == "" || LanguageName(input.Language) == "" || (input.Variant != "" && input.Variant != "A" && input.Variant != "B") {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Enter a valid campaign brief and target language.")
			return
		}

		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		var result Draft
		started := false
		encoder := json.NewEncoder(w)
		controller := http.NewResponseController(w)
		write := func(event any) error {
			if !started {
				w.Header().Set("Content-Type", "application/x-ndjson")
				started = true
			}
			if err := encoder.Encode(event); err != nil {
				return err
			}
			return controller.Flush()
		}
		emit := func(field, text string) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			var target *string
			switch field {
			case "sms":
				target = &result.SMS
			case "email_subject":
				target = &result.EmailSubject
			case "email_body":
				target = &result.EmailBody
			default:
				return errors.New("unsupported draft field")
			}
			if !utf8.ValidString(text) || len(text) > (64<<10)-len(*target) {
				return errors.New("invalid draft chunk")
			}
			*target += text
			if err := write(map[string]string{"type": "delta", "field": field, "text": text}); err != nil {
				cancel()
				return err
			}
			return nil
		}
		err := generate(ctx, strings.TrimSpace(input.Brief), input.Language, input.Variant, emit)
		if ctx.Err() != nil {
			return
		}
		if err != nil || !result.ValidTemplate() {
			if started {
				_ = write(map[string]string{"type": "error"})
			} else {
				campaignhttp.WriteError(w, http.StatusBadGateway, "Could not generate a valid draft.")
			}
			return
		}
		_ = write(struct {
			Type  string `json:"type"`
			Draft Draft  `json:"draft"`
		}{"done", result})
	})
	return mux
}
