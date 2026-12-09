package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"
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
	startup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
		client := claude.New(logger, key)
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
	deliveries := delivery.NewHandler(logger, db, approvals, provider.Send)
	deliveries.Register(mux)
	if err := deliveries.Recover(startup); err != nil {
		logger.Error("delivery recovery is unavailable")
		os.Exit(1)
	}
	cancel()
	go deliveries.Run(context.Background())
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	logger.Error(server.ListenAndServe().Error())
	os.Exit(1)
}
