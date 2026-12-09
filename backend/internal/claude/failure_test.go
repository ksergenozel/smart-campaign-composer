package claude

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/draft"
)

func TestClaudeProviderFailureResponses(t *testing.T) {
	for _, tc := range []struct {
		upstream, status int
		code             string
	}{
		{400, 502, "llm_rejected"}, {401, 502, "llm_rejected"},
		{403, 502, "llm_rejected"}, {404, 502, "llm_rejected"},
		{429, 503, "llm_unavailable"}, {503, 503, "llm_unavailable"},
		{529, 503, "llm_unavailable"}, {0, 503, "llm_unavailable"},
	} {
		for _, endpoint := range []string{"audience", "draft"} {
			t.Run(fmt.Sprintf("%s/%d", endpoint, tc.upstream), func(t *testing.T) {
				provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.upstream == 0 {
						select {
						case <-r.Context().Done():
						case <-time.After(300 * time.Millisecond):
						}
						return
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tc.upstream)
					_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"PRIVATE_PROVIDER_BODY"}}`))
				}))
				defer provider.Close()
				timeout := time.Second
				if tc.upstream == 0 {
					timeout = 100 * time.Millisecond
				}
				client := newClient("test-key", provider.URL, timeout)
				handler := audience.NewPreviewHandler(nil, client.GenerateSegment, time.Now)
				path := "/api/audience/preview"
				body := `{"brief":"Demo"}`
				if endpoint == "draft" {
					handler = draft.NewHandler(client.GenerateDraft)
					path, body = "/api/drafts", `{"brief":"Demo","language":"tr"}`
				}
				r := httptest.NewRecorder()
				handler.ServeHTTP(r, httptest.NewRequestWithContext(context.Background(), http.MethodPost, path, strings.NewReader(body)))
				if r.Code != tc.status || r.Body.String() != `{"code":"`+tc.code+`"}`+"\n" {
					t.Fatalf("want %d %s without provider details, got %d %s", tc.status, tc.code, r.Code, r.Body)
				}
			})
		}
	}
}

func TestClaudeSSEFailureAfterDelta(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		startDraft(w)
		draftText(w, `{"sms":["Hello",`)
		sse(w, "error", `{"type":"error","error":{"type":"overloaded_error","message":"PRIVATE_PROVIDER_BODY"}}`)
	}))
	defer provider.Close()
	r := httptest.NewRecorder()
	draft.NewHandler(newClient("test-key", provider.URL, time.Second).GenerateDraft).ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(`{"brief":"Demo","language":"tr"}`)))
	body := r.Body.String()
	if r.Code != 200 || !strings.Contains(body, `"type":"delta"`) || !strings.HasSuffix(body, "{\"code\":\"llm_unavailable\",\"type\":\"error\"}\n") || strings.Contains(body, "PRIVATE_PROVIDER_BODY") {
		t.Fatalf("expected partial stream and safe terminal failure: %d %s", r.Code, body)
	}
}
