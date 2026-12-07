package audience

import (
	"bytes"
	"encoding/json"
	"errors"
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
	if decoder.Decode(&candidate) != nil || decoder.Decode(new(any)) != io.EOF || len(candidate.Conditions) == 0 || len(candidate.Conditions) > 16 {
		return Segment{}, errInvalidSegment
	}
	for i := range candidate.Conditions {
		c := &candidate.Conditions[i]
		switch {
		case c.Field == "city" && c.Event == "" && c.Window == nil && ((c.Op == "eq" && len(c.Values) == 1) || (c.Op == "in" && len(c.Values) > 0 && len(c.Values) <= 32)):
			for j, v := range c.Values {
				c.Values[j] = strings.TrimSpace(v)
				if c.Values[j] == "" || strings.ContainsRune(v, 0) || len(v) > 120 {
					return Segment{}, errInvalidSegment
				}
			}
		case c.Field == "" && (c.Event == "cart_add" || c.Event == "purchase") && len(c.Values) == 0 && (c.Op == "exists" || c.Op == "not_exists") && c.Window != nil && c.Window.Type == "last_days" && c.Window.Days >= 1 && c.Window.Days <= 365:
		default:
			return Segment{}, errInvalidSegment
		}
	}
	return Segment{Conditions: candidate.Conditions}, nil
}
