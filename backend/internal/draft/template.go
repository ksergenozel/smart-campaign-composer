package draft

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"smart-campaign-composer/backend/internal/channel"
)

const (
	firstName    = "{{first_name}}"
	lastName     = "{{last_name}}"
	SMSLimit     = 160
	SubjectLimit = 80
)

var (
	ErrMissingName = errors.New("required recipient name is missing")
	ErrLengthLimit = errors.New("rendered message exceeds channel limit")
	errTemplate    = errors.New("invalid message template")
)

func (d Draft) ValidTemplate(channels channel.Selection) bool {
	return d.templateIssue(channels) == ""
}

func (d Draft) InvalidTemplateField(channels channel.Selection) string {
	field, _, _ := strings.Cut(d.templateIssue(channels), ":")
	return field
}

// EmailFieldError identifies which email field failed to render.
type EmailFieldError struct {
	Field string
	Err   error
}

func (e *EmailFieldError) Error() string { return e.Err.Error() }
func (e *EmailFieldError) Unwrap() error { return e.Err }

func (d Draft) ForChannels(channels channel.Selection) Draft {
	if !channels.Includes(channel.SMS) {
		d.SMS = ""
	}
	if !channels.Includes(channel.Email) {
		d.EmailSubject, d.EmailBody = "", ""
	}
	return d
}

func (d Draft) templateIssue(channels channel.Selection) string {
	for _, f := range []struct {
		field, text, channel string
		limit                int
	}{{"sms", d.SMS, channel.SMS, SMSLimit}, {"email_subject", d.EmailSubject, channel.Email, SubjectLimit}, {"email_body", d.EmailBody, channel.Email, 0}} {
		if !channels.Includes(f.channel) {
			continue
		}
		if strings.TrimSpace(f.text) == "" || !utf8.ValidString(f.text) || strings.ContainsRune(f.text, 0) {
			return f.field + ": provide nonblank text without NUL characters."
		}
		literal, err := render(f.text, "", "", false)
		if err != nil {
			return f.field + ": use only {{first_name}} and {{last_name}} as placeholders."
		}
		if f.limit > 0 && utf8.RuneCountInString(literal) > f.limit {
			return fmt.Sprintf("%s: shorten the template to %d characters or fewer.", f.field, f.limit)
		}
	}
	return ""
}

// AttachedNameField identifies an invalid name boundary in newly submitted content.
func (d Draft) AttachedNameField() string {
	for _, f := range []struct{ field, text string }{
		{"sms", d.SMS}, {"email_subject", d.EmailSubject}, {"email_body", d.EmailBody},
	} {
		for _, token := range []string{firstName, lastName} {
			for start := 0; ; {
				offset := strings.Index(f.text[start:], token)
				if offset < 0 {
					break
				}
				at := start + offset
				start = at + len(token)
				left, _ := utf8.DecodeLastRuneInString(f.text[:at])
				right, _ := utf8.DecodeRuneInString(f.text[start:])
				if (at > 0 && !nameSeparator(left)) || (start < len(f.text) && !nameSeparator(right)) {
					return f.field
				}
			}
		}
	}
	return ""
}

func nameSeparator(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune(",.!?:;()", r)
}

func (d Draft) RenderSMS(first, last string) (string, error) {
	return renderLimited(d.SMS, first, last, SMSLimit)
}

func (d Draft) RenderEmail(first, last string) (subject, body string, err error) {
	subject, subjectErr := renderLimited(d.EmailSubject, first, last, SubjectLimit)
	body, bodyErr := render(d.EmailBody, first, last, true)
	if errors.Is(bodyErr, ErrMissingName) && !errors.Is(subjectErr, ErrMissingName) {
		return subject, body, &EmailFieldError{"email_body", bodyErr}
	}
	if subjectErr != nil {
		return subject, body, &EmailFieldError{"email_subject", subjectErr}
	}
	if bodyErr != nil {
		return subject, body, &EmailFieldError{"email_body", bodyErr}
	}
	return subject, body, nil
}

func renderLimited(text, first, last string, limit int) (string, error) {
	value, err := render(text, first, last, true)
	if err == nil && utf8.RuneCountInString(value) > limit {
		err = ErrLengthLimit
	}
	return value, err
}

func render(text, first, last string, requireNames bool) (string, error) {
	var out strings.Builder
	for i := 0; i < len(text); {
		if i+1 == len(text) || (text[i:i+2] != "{{" && text[i:i+2] != "}}") {
			out.WriteByte(text[i])
			i++
			continue
		}
		var token, value string
		switch {
		case strings.HasPrefix(text[i:], firstName):
			token, value = firstName, first
		case strings.HasPrefix(text[i:], lastName):
			token, value = lastName, last
		default:
			return "", errTemplate
		}
		i += len(token)
		if i < len(text) && text[i] == '}' {
			return "", errTemplate
		}
		if requireNames && strings.TrimSpace(value) == "" {
			return "", ErrMissingName
		}
		out.WriteString(value)
	}
	return out.String(), nil
}
