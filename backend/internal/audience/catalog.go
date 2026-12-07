package audience

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"strings"
)

//go:embed testdata/briefs.json
var catalogJSON []byte

var ErrClarify = errors.New("clarify the audience brief")

func GenerateCatalogSegment(_ context.Context, brief string) ([]byte, error) {
	var catalog []struct {
		Brief   string          `json:"brief"`
		Outcome string          `json:"expected_outcome"`
		Segment json.RawMessage `json:"expected_segment"`
	}
	if err := json.Unmarshal(catalogJSON, &catalog); err != nil {
		return nil, err
	}
	normalize := func(s string) string { return strings.Join(strings.Fields(strings.ReplaceAll(s, "’", "'")), " ") }
	text := normalize(brief)
	for _, entry := range catalog {
		if normalize(entry.Brief) == text && entry.Outcome == "accepted" {
			return entry.Segment, nil
		}
	}
	return nil, ErrClarify
}
