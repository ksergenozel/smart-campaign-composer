package draft

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The generator must not turn an invented offer into a completed draft.
func TestGenerationRejectsOfferMissingFromBrief(t *testing.T) {
	const brief = "Sepetteki ürünlerde %30 indirim hatırlatması"
	handler := NewHandler(func(_ context.Context, _, _, _ string, stream Stream) error {
		return emitParts(stream.Emit,
			"Sepetinde %35 indirim seni bekliyor.",
			"%30 indirim",
			"Sepetini tamamla.")
	})
	request := httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(`{"brief":"`+brief+`","language":"tr"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	body := response.Body.String()
	if strings.Contains(body, `"type":"done"`) {
		t.Fatalf("invented offer was accepted as a completed draft: %s", body)
	}
	if !strings.Contains(body, `"type":"error"`) && response.Code != http.StatusBadGateway {
		t.Fatalf("expected a terminal failure for an ungrounded offer: %d %s", response.Code, body)
	}
}
