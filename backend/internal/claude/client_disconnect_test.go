package claude

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/testdb"
)

func TestClientDisconnectCancelsClaudeAndStoresNoPreview(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	logger := slog.New(slog.DiscardHandler)
	started := make(chan struct{})
	canceled := make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// HTTP/1 observes the socket closing in the background after consuming the body.
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			t.Errorf("read Claude request: %v", err)
			return
		}
		close(started)
		select {
		case <-r.Context().Done():
			close(canceled)
		case <-time.After(8 * time.Second):
			t.Error("provider did not observe cancellation")
		}
	}))
	defer provider.Close()
	client := newClient(logger, "test-key", provider.URL, 10*time.Second)
	handler := audience.NewPreviewHandler(logger, db, client.GenerateSegment, time.Now)
	served := make(chan struct{})
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(served)
		handler.ServeHTTP(w, r)
	}))
	defer api.Close()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, api.URL+"/api/audience/preview", strings.NewReader(`{"brief":"Demo brief"}`))
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		response, err := api.Client().Do(request)
		if response != nil {
			response.Body.Close()
		}
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("Claude request did not start")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected canceled request, got %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("client did not return after cancellation")
	}
	for _, signal := range []struct {
		name string
		done <-chan struct{}
	}{{"Claude request canceled", canceled}, {"API handler returned", served}} {
		select {
		case <-signal.done:
		case <-time.After(4 * time.Second):
			t.Fatalf("did not observe %s after disconnect", signal.name)
		}
	}
	var stored int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM audience_previews`).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("expected no preview after disconnect, got %d (%v)", stored, err)
	}
}
