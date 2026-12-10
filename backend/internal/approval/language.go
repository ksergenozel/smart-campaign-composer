package approval

import (
	"errors"
	"slices"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/channel"
	"smart-campaign-composer/backend/internal/draft"
)

var ErrLanguageRouting = errors.New("review language routing for the audience")

type Routing struct {
	DirectLanguages []string `json:"direct_languages"`
	Remaining       string   `json:"remaining"`
	Fallback        string   `json:"fallback_language,omitempty"`
	IncludeUnknown  bool     `json:"include_unknown"`
}

type LanguageDraft struct {
	Language string      `json:"language"`
	Variant  string      `json:"variant,omitempty"`
	Draft    draft.Draft `json:"draft"`
}

type LocalizedContent struct {
	Routing  Routing           `json:"routing"`
	ABTest   bool              `json:"ab_test,omitempty"`
	Drafts   []LanguageDraft   `json:"drafts"`
	Channels channel.Selection `json:"channels,omitempty"`
}

func (c *LocalizedContent) valid() bool {
	if !c.validRouting() {
		return false
	}
	for _, item := range c.Drafts {
		if !item.Draft.ValidTemplate(c.Channels) {
			return false
		}
	}
	return true
}

func (c *LocalizedContent) validRouting() bool {
	if c == nil || !c.Channels.Valid() {
		return false
	}
	routing := c.Routing
	if routing.Remaining != "" && routing.Remaining != "skip" && routing.Remaining != "fallback" {
		return false
	}
	required := map[string]bool{}
	for _, language := range routing.DirectLanguages {
		if draft.LanguageName(language) == "" || required[language] {
			return false
		}
		required[language] = true
	}
	if routing.Remaining == "fallback" {
		if draft.LanguageName(routing.Fallback) == "" {
			return false
		}
		required[routing.Fallback] = true
	} else if routing.Fallback != "" || routing.IncludeUnknown {
		return false
	}
	if len(required) == 0 || len(required)*len(c.variants()) != len(c.Drafts) {
		return false
	}
	seen := map[draftKey]bool{}
	for _, item := range c.Drafts {
		key := draftKey{item.Language, item.Variant}
		if !required[item.Language] || seen[key] || !slices.Contains(c.variants(), item.Variant) {
			return false
		}
		seen[key] = true
	}
	return true
}

func (c LocalizedContent) SelectedRecipients(users []audience.Recipient) []audience.Recipient {
	sms, email := c.Channels.Includes(channel.SMS), c.Channels.Includes(channel.Email)
	if sms && email {
		return users
	}
	selected := slices.Clone(users)
	for i := range selected {
		selected[i].SMS = selected[i].SMS && sms
		selected[i].Email = selected[i].Email && email
	}
	return selected
}

func (c LocalizedContent) variants() []string {
	if c.ABTest {
		return []string{"A", "B"}
	}
	return []string{""}
}

type draftKey struct{ language, variant string }

func (c LocalizedContent) byKey() map[draftKey]draft.Draft {
	drafts := make(map[draftKey]draft.Draft, len(c.Drafts))
	for _, item := range c.Drafts {
		drafts[draftKey{item.Language, item.Variant}] = item.Draft.ForChannels(c.Channels)
	}
	return drafts
}

func (c LocalizedContent) hasIdenticalVariants() bool {
	if !c.ABTest {
		return false
	}
	drafts := c.byKey()
	for key, content := range drafts {
		if key.variant == "A" && drafts[draftKey{key.language, "B"}] == content {
			return true
		}
	}
	return false
}

func (r Routing) target(language string) (string, error) {
	if slices.Contains(r.DirectLanguages, language) {
		return language, nil
	}
	if language == "" && !r.IncludeUnknown {
		return "", nil
	}
	switch r.Remaining {
	case "fallback":
		return r.Fallback, nil
	case "skip":
		return "", nil
	default:
		return "", ErrLanguageRouting
	}
}

type LanguageRoute struct {
	audience.LanguageCount
	Target *string `json:"target_language"`
}

func (r Routing) routes(users []audience.Recipient) ([]LanguageRoute, error) {
	counts := audience.CountByLanguage(users)
	result := make([]LanguageRoute, 0, len(counts))
	for _, count := range counts {
		if count.SMS == 0 && count.Email == 0 {
			continue
		}
		language := ""
		if count.Language != nil {
			language = *count.Language
		}
		target, err := r.target(language)
		if err != nil {
			return nil, err
		}
		route := LanguageRoute{LanguageCount: count}
		if target != "" {
			route.Target = &target
		}
		result = append(result, route)
	}
	return result, nil
}
