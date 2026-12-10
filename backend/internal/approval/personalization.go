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

type fieldIssue struct {
	Field    string `json:"field"`
	Language string `json:"language"`
	Variant  string `json:"variant,omitempty"`
	cause    error
}

func (e *fieldIssue) Error() string { return e.cause.Error() }
func (e *fieldIssue) Unwrap() error { return e.cause }

type RenderedMessage struct {
	RecipientID, Channel, Subject, Body, Variant string
}

func (c LocalizedContent) validateMessages(users []audience.Recipient, byDraft map[string]Lengths) (Lengths, error) {
	return c.renderMessages(users, nil, byDraft, nil)
}

func (c LocalizedContent) RenderMessages(approvalID string, users []audience.Recipient, visit func(RenderedMessage) error) (Lengths, error) {
	users = c.SelectedRecipients(users)
	assigned := map[string]string{}
	if c.ABTest {
		var err error
		assigned, err = c.assignVariants(approvalID, users)
		if err != nil {
			return Lengths{}, err
		}
	}
	return c.renderMessages(users, assigned, nil, visit)
}

func (c LocalizedContent) renderMessages(users []audience.Recipient, assigned map[string]string, byDraft map[string]Lengths, visit func(RenderedMessage) error) (Lengths, error) {
	drafts := c.byKey()
	var lengths Lengths
	var resultErr error
	measure := func(maximum **int, text string) {
		if text != "" {
			length := utf8.RuneCountInString(text)
			if *maximum == nil || length > **maximum {
				*maximum = &length
			}
		}
	}
	record := func(err error, field, language, variant string) {
		if err != nil && (resultErr == nil || errors.Is(resultErr, draft.ErrLengthLimit) && !errors.Is(err, draft.ErrLengthLimit)) {
			resultErr = &fieldIssue{field, language, variant, err}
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
		variants := c.variants()
		if assigned != nil {
			variants = []string{assigned[user.ID]}
		}
		for _, variant := range variants {
			content, ok := drafts[draftKey{target, variant}]
			if !ok {
				return lengths, errors.New("missing approved draft")
			}
			key := target
			if variant != "" {
				key += "-" + variant
			}
			local := byDraft[key]
			if user.SMS {
				body, err := content.RenderSMS(user.FirstName, user.LastName)
				record(err, "sms", target, variant)
				measure(&lengths.SMS, body)
				if byDraft != nil {
					measure(&local.SMS, body)
				}
				if resultErr == nil && visit != nil {
					if err := visit(RenderedMessage{user.ID, "sms", "", body, variant}); err != nil {
						return lengths, err
					}
				}
			}
			if user.Email {
				subject, body, err := content.RenderEmail(user.FirstName, user.LastName)
				var issue *draft.EmailFieldError
				if errors.As(err, &issue) {
					record(err, issue.Field, target, variant)
				}
				measure(&lengths.Subject, subject)
				if byDraft != nil {
					measure(&local.Subject, subject)
				}
				if resultErr == nil && visit != nil {
					if err := visit(RenderedMessage{user.ID, "email", subject, body, variant}); err != nil {
						return lengths, err
					}
				}
			}
			if byDraft != nil {
				byDraft[key] = local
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
