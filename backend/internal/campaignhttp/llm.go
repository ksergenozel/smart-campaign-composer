package campaignhttp

import (
	"errors"
	"net/http"
)

var (
	ErrRejected    = errors.New("LLM request rejected")
	ErrUnavailable = errors.New("LLM unavailable")
)

func LLMFailure(err error) (status int, code string) {
	switch {
	case errors.Is(err, ErrRejected):
		return http.StatusBadGateway, "llm_rejected"
	case errors.Is(err, ErrUnavailable):
		return http.StatusServiceUnavailable, "llm_unavailable"
	default:
		return 0, ""
	}
}
