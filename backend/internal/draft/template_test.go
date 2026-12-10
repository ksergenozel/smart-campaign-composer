package draft

import (
	"errors"
	"strings"
	"testing"
)

func TestTemplateSyntax(t *testing.T) {
	for _, tc := range []struct {
		text  string
		valid bool
	}{
		{"Plain {text}", true},
		{"{{first_name}} {{last_name}} {{first_name}}", true},
		{"Ömer'e yaz", true},
		{"Merhaba {{first_name}},", true},
		{"({{first_name}})\u00a0{{last_name}}!", true},
		{"{{last_name}}{{first_name}}", false},
		{"{{first_name}}'e", false},
		{"{{last_name}}’a", false},
		{"{{first_name}}-e", false},
		{"{{first_name}}e", false},
		{"Sayın{{first_name}}", false},
		{"{{last_name}}2", false},
		{"{{city}}", false},
		{"{{ first_name }}", false},
		{"{{first_name}", false},
		{"first_name}}", false},
		{"{{{first_name}}}", false},
		{"{{first_name}}}", false},
		{"{{first_name{{last_name}}", false},
	} {
		t.Run(tc.text, func(t *testing.T) {
			d := Draft{SMS: tc.text, EmailSubject: "Subject", EmailBody: "Body"}
			if got := d.GeneratedIssue("", nil) == ""; got != tc.valid {
				t.Fatalf("generated template valid = %v, want %v", got, tc.valid)
			}
		})
	}
}

func TestRenderUsesNamesAsData(t *testing.T) {
	d := Draft{SMS: "{{first_name}} {{first_name}}", EmailSubject: "Sayın {{last_name}}", EmailBody: "Merhaba {{first_name}} {{last_name}}"}
	sms, err := d.RenderSMS("Şükrü", "")
	if err != nil || sms != "Şükrü Şükrü" {
		t.Fatalf("unexpected SMS: %q (%v)", sms, err)
	}
	if _, _, err := d.RenderEmail("Şükrü", " \t"); !errors.Is(err, ErrMissingName) {
		t.Fatalf("missing last name = %v", err)
	}
	subject, body, err := d.RenderEmail("Şükrü", "{{first_name}}")
	if err != nil || subject != "Sayın {{first_name}}" || body != "Merhaba Şükrü {{first_name}}" {
		t.Fatalf("unexpected email: %q %q (%v)", subject, body, err)
	}
}

func TestRenderChecksExactUnicodeLimits(t *testing.T) {
	d := Draft{SMS: strings.Repeat("ş", 157) + " {{first_name}}", EmailSubject: strings.Repeat("ğ", 77) + " {{last_name}}", EmailBody: "Body"}
	if !d.ValidTemplate(nil) {
		t.Fatal("placeholders must not count as literal characters")
	}
	if _, err := d.RenderSMS("Çı", ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.RenderEmail("", "Öz"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.RenderSMS("Çın", ""); !errors.Is(err, ErrLengthLimit) {
		t.Fatalf("SMS overflow = %v", err)
	}
	if _, _, err := d.RenderEmail("", "Özğ"); !errors.Is(err, ErrLengthLimit) {
		t.Fatalf("subject overflow = %v", err)
	}
}
