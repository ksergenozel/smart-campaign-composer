package audience

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Condition struct {
	Field  string   `json:"field,omitempty"`
	Event  string   `json:"event,omitempty"`
	Op     string   `json:"op"`
	Values []string `json:"values,omitempty"`
	Window *Window  `json:"window,omitempty"`
}

type Window struct {
	Type string `json:"type"`
	Days int    `json:"days"`
}

var errInvalidSegment = errors.New("invalid audience segment")

func ParseSegment(raw []byte) (Segment, error) {
	// Decode only the public rule shape, not the historical demo segment.
	var candidate struct {
		Conditions []Condition `json:"conditions"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&candidate) != nil || decoder.Decode(new(any)) != io.EOF {
		return Segment{}, errors.New("Return exactly one JSON object with supported conditions.")
	}
	if len(candidate.Conditions) == 0 || len(candidate.Conditions) > 16 {
		return Segment{}, errors.New("Use 1 to 16 conditions.")
	}
	for i := range candidate.Conditions {
		if reason := validateCondition(&candidate.Conditions[i]); reason != "" {
			return Segment{}, fmt.Errorf("Condition %d: %s", i+1, reason)
		}
	}
	return Segment{Conditions: candidate.Conditions}, nil
}

// Reasons may be sent to the model, so never include candidate text.
func validateCondition(c *Condition) string {
	switch {
	case c.Field == "city" && c.Event == "" && c.Window == nil:
		if !(c.Op == "eq" && len(c.Values) == 1 || c.Op == "in" && len(c.Values) > 0 && len(c.Values) <= 32) {
			return "city requires eq with one value or in with 1 to 32 values."
		}
		for i, v := range c.Values {
			c.Values[i] = strings.TrimSpace(v)
			if c.Values[i] == "" || strings.ContainsRune(v, 0) || len(v) > 120 {
				return "city values must be nonblank and at most 120 bytes, with no NUL."
			}
		}
	case c.Field == "" && (c.Event == "cart_add" || c.Event == "purchase") && len(c.Values) == 0:
		if c.Op != "exists" && c.Op != "not_exists" {
			return "events require exists or not_exists."
		}
		if c.Window == nil || c.Window.Type != "last_days" {
			return "events require a last_days window."
		}
		if c.Window.Days < 1 || c.Window.Days > 365 {
			return "days must be between 1 and 365."
		}
	default:
		return "use a supported city or event condition, not both."
	}
	return ""
}
