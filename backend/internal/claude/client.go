package claude

import (
	"errors"
	"io"
	"net/http"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const maxResponseBytes = 1 << 20

var errProvider = errors.New("Claude generation failed")

type Client struct {
	sdk     anthropic.Client
	timeout time.Duration
}

func New(apiKey string) *Client {
	return newClient(apiKey, "https://api.anthropic.com/", 45*time.Second)
}

func newClient(apiKey, baseURL string, timeout time.Duration) *Client {
	return &Client{timeout: timeout, sdk: anthropic.NewClient(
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
