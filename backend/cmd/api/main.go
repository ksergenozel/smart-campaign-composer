package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/claude"
	"smart-campaign-composer/backend/internal/delivery"
	"smart-campaign-composer/backend/internal/draft"
	"smart-campaign-composer/backend/internal/storage"
	"smart-campaign-composer/backend/internal/workspace"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "api")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	db, err := storage.Open(startup, os.Getenv("DATABASE_URL"))
	if err != nil {
		logger.Error("database connection is unavailable")
		os.Exit(1)
	}
	defer db.Close()
	provider := delivery.NewMockProvider(db)
	if err := provider.ConfigureScenario(os.Getenv("MOCK_DELIVERY_SCENARIO")); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	if err := storage.Migrate(startup, db); err != nil {
		logger.Error("database schema is unavailable")
		os.Exit(1)
	}

	if err := audience.Seed(startup, db, time.Now()); err != nil {
		logger.Error("audience seed is unavailable")
		os.Exit(1)
	}

	previewHandler := audience.NewDemoPreviewHandler(logger, db, time.Now)
	generateDraft := draft.MockGenerate
	key := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
	if key != "" {
		client, err := claude.New(logger, key, os.Getenv("ANTHROPIC_MODEL"), os.Getenv("ANTHROPIC_EFFORT"))
		if err != nil {
			logger.Error(err.Error())
			os.Exit(1)
		}
		previewHandler = audience.NewPreviewHandler(logger, db, client.GenerateSegment, time.Now)
		generateDraft = client.GenerateDraft
	}
	mux := http.NewServeMux()
	workspace.Register(mux, db, key != "")
	mux.Handle("POST /api/drafts", draft.NewHandler(generateDraft))
	mux.Handle("POST /api/audience/preview", previewHandler)
	approvals := approval.NewHandler(logger, db)
	mux.Handle("POST /api/approvals", approvals)
	mux.HandleFunc("POST /api/approvals/check", approvals.Check)
	deliveries := delivery.NewHandler(logger, db, approvals, provider)
	deliveries.Register(mux)
	if err := deliveries.Recover(startup); err != nil {
		logger.Error("delivery recovery is unavailable")
		os.Exit(1)
	}
	cancel()
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		deliveries.Run(ctx)
	}()
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	serverDone := make(chan error, 1)
	go func() { serverDone <- server.ListenAndServe() }()
	var serveErr error
	select {
	case <-ctx.Done():
	case serveErr = <-serverDone:
	}
	stop()
	shutdown, finish := context.WithTimeout(context.Background(), 10*time.Second)
	defer finish()
	if err := server.Shutdown(shutdown); err != nil {
		logger.Error("http shutdown did not finish")
		_ = server.Close()
	}
	<-workerDone
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		logger.Error(serveErr.Error())
		os.Exit(1)
	}
}
