package draft

import (
	"errors"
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

func (d Draft) ValidTemplate() bool {
	for _, f := range []struct {
		text  string
		limit int
	}{{d.SMS, SMSLimit}, {d.EmailSubject, SubjectLimit}, {d.EmailBody, 0}} {
		if strings.TrimSpace(f.text) == "" || !utf8.ValidString(f.text) || strings.ContainsRune(f.text, 0) {
			return false
		}
		literal, err := render(f.text, "", "", false)
		if err != nil || (f.limit > 0 && utf8.RuneCountInString(literal) > f.limit) {
			return false
		}
	}
	return true
}

func (d Draft) UsesTemplate() bool {
	for _, text := range []string{d.SMS, d.EmailSubject, d.EmailBody} {
		if strings.Contains(text, "{{") || strings.Contains(text, "}}") {
			return true
		}
	}
	return false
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
