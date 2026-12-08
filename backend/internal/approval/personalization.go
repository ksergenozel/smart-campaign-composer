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

func (c LocalizedContent) RenderMessages(users []audience.Recipient, visit func(RenderedMessage) error) (Lengths, error) {
	drafts := make(map[string]draft.Draft, len(c.Drafts))
	for _, item := range c.Drafts {
		drafts[item.Language] = item.Draft
	}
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
		if !user.SMS && !user.Email {
			continue
		}
		target, err := c.Routing.target(user.Language)
		if err != nil {
			return lengths, err
		}
		if target == "" {
			continue
		}
		content := drafts[target]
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
