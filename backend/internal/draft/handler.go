package draft

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"smart-campaign-composer/backend/internal/campaignhttp"
	"smart-campaign-composer/backend/internal/channel"
)

type Draft struct {
	SMS          string `json:"sms"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

var ErrRepairExhausted = errors.New("draft repair exhausted")

const repairExhaustedCode = "draft_repair_exhausted"

type Stream struct {
	Channels      channel.Selection
	Emit          func(field, text string) error
	Reset         func() error
	TemplateIssue func() string
}

func NewHandler(generate func(context.Context, string, string, string, Stream) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/drafts", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Brief    string            `json:"brief"`
			Language string            `json:"language"`
			Variant  string            `json:"variant"`
			Channels channel.Selection `json:"channels"`
		}
		if !campaignhttp.ReadBriefRequest(w, r, &input) || strings.TrimSpace(input.Brief) == "" || LanguageName(input.Language) == "" || (input.Variant != "" && input.Variant != "A" && input.Variant != "B") {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Enter a valid campaign brief and target language.")
			return
		}
		if !input.Channels.Valid() {
			campaignhttp.WriteError(w, http.StatusBadRequest, "Choose at least one supported channel.")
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
				if !input.Channels.Includes(channel.SMS) {
					return errors.New("unsupported draft field")
				}
				target = &result.SMS
			case "email_subject", "email_body":
				if !input.Channels.Includes(channel.Email) {
					return errors.New("unsupported draft field")
				}
				target = &result.EmailSubject
				if field == "email_body" {
					target = &result.EmailBody
				}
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
		brief := strings.TrimSpace(input.Brief)
		stream := Stream{
			Channels: input.Channels,
			Emit:     emit,
			Reset: func() error {
				if err := ctx.Err(); err != nil {
					return err
				}
				result = Draft{}
				if err := write(map[string]string{"type": "reset"}); err != nil {
					cancel()
					return err
				}
				return nil
			},
			TemplateIssue: func() string { return result.GeneratedIssue(brief, input.Channels) },
		}
		err := generate(ctx, brief, input.Language, input.Variant, stream)
		if ctx.Err() != nil {
			return
		}
		if err != nil || stream.TemplateIssue() != "" {
			status, code := campaignhttp.LLMFailure(err)
			if errors.Is(err, ErrRepairExhausted) {
				status, code = http.StatusBadGateway, repairExhaustedCode
			}
			if started {
				event := map[string]string{"type": "error"}
				if code != "" {
					event["code"] = code
				}
				_ = write(event)
			} else if code != "" {
				campaignhttp.WriteJSON(w, status, map[string]string{"code": code})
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
