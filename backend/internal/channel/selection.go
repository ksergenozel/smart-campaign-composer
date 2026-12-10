package channel

import (
	"encoding/json"
	"errors"
	"slices"
)

const (
	SMS   = "sms"
	Email = "email"
)

// Selection is nil only when channels was omitted. An explicit empty list is not a selection.
type Selection []string

func (s *Selection) UnmarshalJSON(data []byte) error {
	var channels []string
	if err := json.Unmarshal(data, &channels); err != nil {
		return err
	}
	if channels == nil {
		return errors.New("channels must be an array")
	}
	*s = channels
	return nil
}

func (s Selection) Valid() bool {
	return s == nil || len(s) == 1 && (s[0] == SMS || s[0] == Email) ||
		len(s) == 2 && s.Includes(SMS) && s.Includes(Email)
}

func (s Selection) Includes(name string) bool {
	return s == nil || slices.Contains(s, name)
}
