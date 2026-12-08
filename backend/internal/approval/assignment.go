package approval

import (
	"bytes"
	"crypto/sha256"
	"sort"

	"smart-campaign-composer/backend/internal/audience"
)

func (c LocalizedContent) assignVariants(approvalID string, users []audience.Recipient) (map[string]string, error) {
	type candidate struct {
		id    string
		score [sha256.Size]byte
	}
	groups := map[string][]candidate{}
	var languages []string
	for _, user := range users {
		if !user.SMS && !user.Email {
			continue
		}
		target, err := c.Routing.target(user.Language)
		if err != nil {
			return nil, err
		}
		if target == "" {
			continue
		}
		if groups[target] == nil {
			languages = append(languages, target)
		}
		groups[target] = append(groups[target], candidate{user.ID, sha256.Sum256([]byte(approvalID + "\x00" + user.ID))})
	}
	sort.Strings(languages)
	assigned := make(map[string]string, len(users))
	next := "A"
	for _, language := range languages {
		group := groups[language]
		sort.Slice(group, func(i, j int) bool {
			if order := bytes.Compare(group[i].score[:], group[j].score[:]); order != 0 {
				return order < 0
			}
			return group[i].id < group[j].id
		})
		// Carry the next variant across groups so odd-sized groups balance globally.
		for _, user := range group {
			assigned[user.id] = next
			if next == "A" {
				next = "B"
			} else {
				next = "A"
			}
		}
	}
	return assigned, nil
}
