package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"regexp"
	"slices"
	"strings"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/campaignhttp"
	"smart-campaign-composer/backend/internal/claude"
	"smart-campaign-composer/backend/internal/draft"
)

var errBudget = errors.New("budget limit reached")

type price struct{ Input, Output float64 }
type budget struct{ Max, Used int64 }

func (p price) cost(input, output int64) int64 {
	return int64(math.Ceil(float64(input)*p.Input + float64(output)*p.Output))
}

type model struct {
	ID     string `json:"model"`
	Effort string `json:"effort"`
}
type fixture struct {
	ID      string          `json:"id"`
	Brief   string          `json:"brief"`
	Outcome string          `json:"expected_outcome"`
	Segment json.RawMessage `json:"expected_segment"`
}
type attempt struct {
	Outcome    string `json:"outcome"`
	Input      int64  `json:"input_tokens"`
	Output     int64  `json:"output_tokens"`
	UsageKnown bool   `json:"usage_known"`
	Duration   int64  `json:"duration_ms"`
	FirstText  int64  `json:"first_text_ms,omitempty"`
	Cost       int64  `json:"budget_microusd"`
}
type result struct {
	model
	ID        string    `json:"case"`
	Operation string    `json:"operation"`
	Outcome   string    `json:"outcome"`
	Pass      bool      `json:"pass"`
	FirstPass bool      `json:"first_pass"`
	Draft     *checks   `json:"draft_checks,omitempty"`
	Attempts  []attempt `json:"attempts"`
}

func evaluate(ctx context.Context, base, key string, m model, p price, b *budget, f fixture, operation string) (result, error) {
	r := result{model: m, ID: f.ID, Operation: operation, Attempts: []attempt{}}
	var reserved int64
	hooks := claude.Evaluation{
		Before: func(_ context.Context, _ string, max int64, count func() (int64, error)) error {
			if p.cost(0, max) > b.Max-b.Used {
				return errBudget
			}
			input, err := count()
			if err != nil {
				return err
			}
			if input <= 0 || input > 79_000 {
				return errors.New("token estimate outside eval limits")
			}
			reserved = p.cost(input+input/4+256, max)
			if reserved > b.Max-b.Used {
				return errBudget
			}
			b.Used += reserved
			return nil
		},
		After: func(a claude.Attempt) {
			charge := reserved
			if a.Known {
				charge = p.cost(a.Input, a.Output)
				b.Used += charge - reserved
			}
			r.Attempts = append(r.Attempts, attempt{a.Outcome, a.Input, a.Output, a.Known, a.Duration.Milliseconds(), a.FirstText.Milliseconds(), charge})
		},
	}
	c, err := claude.NewEvaluationClient(slog.New(slog.DiscardHandler), key, base, m.ID, m.Effort, hooks)
	if err != nil {
		return r, err
	}
	switch operation {
	case "audience":
		var candidate audience.Candidate
		candidate, err = c.GenerateSegment(ctx, f.Brief)
		r.Pass = scoreAudience(f, candidate.Segment, err)
	case "draft":
		var d draft.Draft
		err = c.GenerateDraft(ctx, f.Brief, "tr", "", draft.Stream{
			Emit: func(field, text string) error {
				switch field {
				case "sms":
					d.SMS += text
				case "email_subject":
					d.EmailSubject += text
				case "email_body":
					d.EmailBody += text
				}
				return nil
			},
			Reset:         func() error { d = draft.Draft{}; return nil },
			TemplateIssue: func() string { return d.GeneratedIssue(f.Brief, nil) },
		})
		check := draftChecks(f.Brief, d.SMS, d.EmailSubject, d.EmailBody)
		r.Draft = &check
		r.Pass = err == nil && check.Pass()
	}
	r.FirstPass = r.Pass && len(r.Attempts) == 1
	switch {
	case errors.Is(err, errBudget):
		r.Outcome = "budget_stop"
		return r, errBudget
	case errors.Is(err, audience.ErrClarify):
		r.Outcome = "clarify"
	case errors.Is(err, audience.ErrRepairExhausted) || errors.Is(err, draft.ErrRepairExhausted):
		r.Outcome = "repair_exhausted"
	case errors.Is(err, context.Canceled):
		r.Outcome = "canceled"
	case err != nil:
		_, r.Outcome = campaignhttp.LLMFailure(err)
		if r.Outcome == "" {
			r.Outcome = "provider_or_preflight_error"
		}
	case r.Pass:
		r.Outcome = "pass"
	default:
		r.Outcome = "mismatch"
	}
	if b.Used > b.Max {
		return r, errBudget
	}
	return r, ctx.Err()
}

func scoreAudience(f fixture, raw []byte, err error) bool {
	if f.Outcome == "clarify" {
		return errors.Is(err, audience.ErrClarify)
	}
	if err != nil {
		return false
	}
	expected, e := audience.ParseSegment(f.Segment)
	actual, a := audience.ParseSegment(raw)
	if e != nil || a != nil {
		return false
	}
	canonical := func(s audience.Segment) []string {
		conditions := make([]string, 0, len(s.Conditions))
		for _, c := range s.Conditions {
			slices.Sort(c.Values)
			data, _ := json.Marshal(c)
			conditions = append(conditions, string(data))
		}
		slices.Sort(conditions)
		return conditions
	}
	return slices.Equal(canonical(expected), canonical(actual))
}

type checks struct {
	Template     bool `json:"template"`
	SMSLimit     bool `json:"sms_limit"`
	SubjectLimit bool `json:"subject_limit"`
	Grounded     bool `json:"offers_grounded"`
	HasURL       bool `json:"has_url"`
}

var urlPattern = regexp.MustCompile(`(?i)(?:[a-z][a-z0-9+.-]*://|www\.)[^\s<>]+`)

func draftChecks(brief, sms, subject, body string) checks {
	d := draft.Draft{SMS: sms, EmailSubject: subject, EmailBody: body}
	_, smsErr := d.RenderSMS("Deneme", "Örneksoy")
	_, _, emailErr := d.RenderEmail("Deneme", "Örneksoy")
	return checks{d.ValidTemplate(nil) && d.AttachedNameField() == "", smsErr == nil, emailErr == nil, d.GroundedIn(brief), urlPattern.MatchString(strings.Join([]string{sms, subject, body}, "\n"))}
}
func (c checks) Pass() bool {
	return c.Template && c.SMSLimit && c.SubjectLimit && c.Grounded && !c.HasURL
}
