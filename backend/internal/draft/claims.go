package draft

import (
	"regexp"
	"strings"
	"unicode"

	"smart-campaign-composer/backend/internal/channel"
)

// shortcut: checks digit-based values with explicit units, not the meaning of an offer.
var offerTokens = regexp.MustCompile(`[+-]?[0-9]+(?:[.,][0-9]+|[\p{Zs}][0-9]{3}\b)*|[\p{L}\p{M}]+|[^\p{Z}\s]`)

// GeneratedIssue checks a model-generated draft: its template must be valid
// and every offer must come from the brief. Marketer edits are checked only
// for template validity, so a marketer can write any offer they choose.
func (d Draft) GeneratedIssue(brief string, channels channel.Selection) string {
	d = d.ForChannels(channels)
	if issue := d.templateIssue(channels); issue != "" {
		return issue
	}
	if field := d.AttachedNameField(); field != "" {
		return field + ": separate each name placeholder with spaces or punctuation; do not attach suffixes."
	}
	if !d.GroundedIn(brief) {
		return "offers: use only percentages and amounts from the campaign brief."
	}
	return ""
}

// GroundedIn reports whether every offer in the draft also appears in the
// brief. The model must not invent discounts or amounts the marketer never wrote.
func (d Draft) GroundedIn(brief string) bool {
	allowed := offerSet(brief)
	for _, text := range []string{d.SMS, d.EmailSubject, d.EmailBody} {
		for offer := range offerSet(text) {
			if !allowed[offer] {
				return false
			}
		}
	}
	return true
}

func offerSet(text string) map[string]bool {
	set := map[string]bool{}
	tokens := offerTokens.FindAllString(strings.ToLower(text), -1)
	usedSuffix := -1
	for i, token := range tokens {
		number := strings.TrimLeft(token, "+-")
		if number == "" || number[0] < '0' || number[0] > '9' {
			continue
		}
		unit := ""
		prefix := ""
		if i > 0 && i-1 != usedSuffix {
			prefix = tokens[i-1]
		}
		if prefix == "%" || prefix == "yüzde" || strings.ContainsAny(prefix, "₺$€£") {
			unit = offerUnit(prefix)
		} else if i+1 < len(tokens) {
			unit = offerUnit(tokens[i+1])
			if tokens[i+1] == "pour" && i+2 < len(tokens) && tokens[i+2] == "cent" {
				unit = "%"
			}
			if unit != "" {
				usedSuffix = i + 1
			}
		}
		if unit == "" {
			unit = offerUnit(prefix)
		}
		if unit != "" {
			set[unit+strings.Map(func(r rune) rune {
				if unicode.IsSpace(r) {
					return -1
				}
				return r
			}, token)] = true
		}
	}
	return set
}

func offerUnit(token string) string {
	switch token {
	case "%", "yüzde", "percent", "pourcent", "prozent":
		return "%"
	case "₺", "tl", "try", "lira":
		return "TRY"
	case "€", "eur", "euro", "euros":
		return "EUR"
	case "$", "usd":
		return "USD"
	case "£", "gbp":
		return "GBP"
	default:
		return ""
	}
}
