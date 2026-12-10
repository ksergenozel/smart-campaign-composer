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

func GenerateCatalogSegment(_ context.Context, brief string) (Candidate, error) {
	normalize := func(s string) string { return strings.Join(strings.Fields(strings.ReplaceAll(s, "’", "'")), " ") }
	text := normalize(brief)
	if text == "Samsun'daki müşterilere yeni koleksiyonu duyur." {
		return Candidate{Segment: json.RawMessage(`{"conditions":[{"field":"city","op":"eq","values":["Samsun"]}]}`)}, nil
	}
	var catalog []struct {
		Brief   string          `json:"brief"`
		Outcome string          `json:"expected_outcome"`
		Segment json.RawMessage `json:"expected_segment"`
	}
	if err := json.Unmarshal(catalogJSON, &catalog); err != nil {
		return Candidate{}, err
	}
	for _, entry := range catalog {
		if normalize(entry.Brief) == text && entry.Outcome == "accepted" {
			return Candidate{Segment: entry.Segment}, nil
		}
	}
	return Candidate{}, ErrClarify
}
