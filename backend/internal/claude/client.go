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
	sdk        anthropic.Client
	timeout    time.Duration
	logger     *slog.Logger
	model      string
	effort     anthropic.OutputConfigEffort
	evaluation *Evaluation
}

// New reads model and effort from the environment-backed settings. Empty values use the defaults.
func New(logger *slog.Logger, apiKey, model, effort string) (*Client, error) {
	return newConfiguredClient(logger, apiKey, "https://api.anthropic.com/", 45*time.Second, model, effort)
}

func newConfiguredClient(logger *slog.Logger, apiKey, baseURL string, timeout time.Duration, model, effort string) (*Client, error) {
	if model == "" {
		model = defaultModel
	}
	level, err := parseEffort(effort)
	if err != nil {
		return nil, err
	}
	client := newClient(logger, apiKey, baseURL, timeout)
	client.model = model
	client.effort = level
	return client, nil
}

const (
	defaultModel  = "claude-haiku-5-5"
	defaultEffort = anthropic.OutputConfigEffortLow
)

func parseEffort(value string) (anthropic.OutputConfigEffort, error) {
	switch value {
	case "":
		return defaultEffort, nil
	case string(anthropic.OutputConfigEffortLow), string(anthropic.OutputConfigEffortMedium), string(anthropic.OutputConfigEffortHigh):
		return anthropic.OutputConfigEffort(value), nil
	default:
		return "", errors.New("ANTHROPIC_EFFORT must be low, medium, or high")
	}
}

func newClient(logger *slog.Logger, apiKey, baseURL string, timeout time.Duration) *Client {
	return &Client{timeout: timeout, logger: logger, model: defaultModel, effort: defaultEffort, sdk: anthropic.NewClient(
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

// Evaluation observes paid attempts without changing prompts or retry behavior.
type Evaluation struct {
	Before func(context.Context, string, int64, func() (int64, error)) error
	After  func(Attempt)
}

type Attempt struct {
	Input, Output       int64
	Known               bool
	Duration, FirstText time.Duration
	Outcome             string
}

func NewEvaluationClient(logger *slog.Logger, key, baseURL, model, effort string, hooks Evaluation) (*Client, error) {
	c, err := newConfiguredClient(logger, key, baseURL, 45*time.Second, model, effort)
	if err == nil {
		c.evaluation = &hooks
	}
	return c, err
}

func (c *Client) beginAttempt(ctx context.Context, operation string, p anthropic.MessageNewParams) error {
	if c.evaluation == nil {
		return nil
	}
	return c.evaluation.Before(ctx, operation, p.MaxTokens, func() (int64, error) {
		count, err := c.sdk.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{
			Model: p.Model, Messages: p.Messages, OutputConfig: p.OutputConfig,
			System: anthropic.MessageCountTokensParamsSystemUnion{OfTextBlockArray: p.System},
		})
		if err != nil {
			return 0, classifyFailure(err)
		}
		return count.InputTokens, nil
	})
}

func (c *Client) logCall(ctx context.Context, operation string, attempt int, started time.Time, outcome string, usage Attempt) {
	if c.evaluation != nil {
		usage.Duration = time.Since(started)
		usage.Outcome = outcome
		c.evaluation.After(usage)
	}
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

func (c *Client) params(brief, instruction string, schema map[string]any) anthropic.MessageNewParams {
	return anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 4096,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(brief))},
		System:    []anthropic.TextBlockParam{{Text: instruction}},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: c.effort,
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
