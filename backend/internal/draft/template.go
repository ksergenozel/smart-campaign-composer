package draft

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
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

func (d Draft) ValidTemplate() bool { return d.templateIssue() == "" }

func (d Draft) templateIssue() string {
	for _, f := range []struct {
		field, text string
		limit       int
	}{{"sms", d.SMS, SMSLimit}, {"email_subject", d.EmailSubject, SubjectLimit}, {"email_body", d.EmailBody, 0}} {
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

func (d Draft) RenderSMS(first, last string) (string, error) {
	return renderLimited(d.SMS, first, last, SMSLimit)
}

func (d Draft) RenderEmail(first, last string) (subject, body string, err error) {
	subject, subjectErr := renderLimited(d.EmailSubject, first, last, SubjectLimit)
	body, bodyErr := render(d.EmailBody, first, last, true)
	if errors.Is(subjectErr, ErrMissingName) || errors.Is(bodyErr, ErrMissingName) {
		return subject, body, ErrMissingName
	}
	if subjectErr != nil {
		return subject, body, subjectErr
	}
	return subject, body, bodyErr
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
