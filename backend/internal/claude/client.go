package claude

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

const maxResponseBytes = 1 << 20

var errProvider = errors.New("Claude generation failed")

func classifyFailure(err error) error {
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	var api *anthropic.Error
	if errors.As(err, &api) {
		switch api.StatusCode {
		case 400, 401, 403, 404:
			return campaignhttp.ErrRejected
		case 429:
			return campaignhttp.ErrUnavailable
		case 200:
			// The SDK uses the original HTTP status for errors inside an SSE response.
			switch api.Type() {
			case "invalid_request_error", "authentication_error", "permission_error", "not_found_error":
				return campaignhttp.ErrRejected
			case "rate_limit_error", "api_error", "overloaded_error":
				return campaignhttp.ErrUnavailable
			}
		}
		if api.StatusCode >= 500 && api.StatusCode <= 599 {
			return campaignhttp.ErrUnavailable
		}
		return errProvider
	}
	if errors.Is(err, errProvider) {
		return errProvider
	}
	var network net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &network) {
		return campaignhttp.ErrUnavailable
	}
	return errProvider
}

type Client struct {
	sdk     anthropic.Client
	timeout time.Duration
	logger  *slog.Logger
}

func New(logger *slog.Logger, apiKey string) *Client {
	return newClient(logger, apiKey, "https://api.anthropic.com/", 45*time.Second)
}

func newClient(logger *slog.Logger, apiKey, baseURL string, timeout time.Duration) *Client {
	return &Client{timeout: timeout, logger: logger, sdk: anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		option.WithBaseURL(baseURL),
		option.WithAPIKey(apiKey),
		option.WithMaxRetries(0),
		option.WithHTTPClient(&http.Client{
			Timeout:       timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Transport:     cappedTransport{},
		}),
	)}
}

func (c *Client) logCall(ctx context.Context, operation string, attempt int, started time.Time, outcome string) {
	level := slog.LevelInfo
	if outcome != "ok" && outcome != "clarify" && outcome != "canceled" {
		level = slog.LevelWarn
	}
	c.logger.Log(ctx, level, "claude_call", "operation", operation, "attempt", attempt, "outcome", outcome, "duration_ms", time.Since(started).Milliseconds())
}

func callOutcome(err error) string {
	if _, code := campaignhttp.LLMFailure(err); code != "" {
		return code
	}
	if errors.Is(err, context.Canceled) {
		return "canceled"
	}
	if err == nil {
		return "ok"
	}
	return "invalid_output"
}

func params(brief, instruction string, schema map[string]any) anthropic.MessageNewParams {
	return anthropic.MessageNewParams{
		Model:     "claude-haiku-5-5",
		MaxTokens: 4096,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(brief))},
		System:    []anthropic.TextBlockParam{{Text: instruction}},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: "low",
			Format: anthropic.JSONOutputFormatParam{Schema: schema},
		},
	}
}

func objectSchema(properties map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
}

type cappedTransport struct{}

func (cappedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	response, err := http.DefaultTransport.RoundTrip(req)
	if err == nil {
		response.Body = &cappedBody{ReadCloser: response.Body, remaining: maxResponseBytes}
	}
	return response, err
}

type cappedBody struct {
	io.ReadCloser
	remaining int
}

func (b *cappedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p[:min(len(p), b.remaining+1)])
	if n > b.remaining {
		b.remaining = 0
		return 0, errProvider
	}
	b.remaining -= n
	return n, err
}
