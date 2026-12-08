package approval

import (
	"errors"
	"slices"

	"smart-campaign-composer/backend/internal/audience"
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
	Draft    draft.Draft `json:"draft"`
}

type LocalizedContent struct {
	Routing Routing         `json:"routing"`
	Drafts  []LanguageDraft `json:"drafts"`
}

func (c *LocalizedContent) valid() bool {
	if c == nil {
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
	if len(required) == 0 || len(required) != len(c.Drafts) {
		return false
	}
	for _, item := range c.Drafts {
		if !required[item.Language] || !item.Draft.ValidTemplate() {
			return false
		}
		delete(required, item.Language)
	}
	return true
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
