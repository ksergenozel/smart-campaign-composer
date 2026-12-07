package approval

import (
	"errors"
	"unicode/utf8"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/draft"
)

type Lengths struct {
	SMS     *int `json:"max_sms_chars"`
	Subject *int `json:"max_email_subject_chars"`
}

type RenderedMessage struct {
	RecipientID, Channel, Subject, Body string
}

func RenderMessages(content draft.Draft, users []audience.Recipient, visit func(RenderedMessage) error) (Lengths, error) {
	var lengths Lengths
	var resultErr error
	measure := func(maximum **int, text string, err error) {
		if text != "" {
			length := utf8.RuneCountInString(text)
			if *maximum == nil || length > **maximum {
				*maximum = &length
			}
		}
		if err != nil && (resultErr == nil || !errors.Is(err, draft.ErrLengthLimit)) {
			resultErr = err
		}
	}
	for _, user := range users {
		if user.SMS {
			body, err := content.RenderSMS(user.FirstName, user.LastName)
			measure(&lengths.SMS, body, err)
			if resultErr == nil && visit != nil {
				if err := visit(RenderedMessage{user.ID, "sms", "", body}); err != nil {
					return lengths, err
				}
			}
		}
		if user.Email {
			subject, body, err := content.RenderEmail(user.FirstName, user.LastName)
			measure(&lengths.Subject, subject, err)
			if resultErr == nil && visit != nil {
				if err := visit(RenderedMessage{user.ID, "email", subject, body}); err != nil {
					return lengths, err
				}
			}
		}
	}
	return lengths, resultErr
}

func PersonalizationErrorCode(err error) string {
	switch {
	case errors.Is(err, draft.ErrMissingName):
		return "missing_name"
	case errors.Is(err, draft.ErrLengthLimit):
		return "length_limit"
	default:
		return ""
	}
}
