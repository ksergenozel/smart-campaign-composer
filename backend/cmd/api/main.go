package main

import (
	"context"
	"log"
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
	startup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := storage.Open(startup, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("database connection is unavailable")
	}
	defer db.Close()
	provider := delivery.NewMockProvider(db)
	if err := provider.ConfigureScenario(os.Getenv("MOCK_DELIVERY_SCENARIO")); err != nil {
		log.Fatal(err)
	}
	if err := storage.Migrate(startup, db); err != nil {
		log.Fatal("database schema is unavailable")
	}

	if err := audience.Seed(startup, db, time.Now()); err != nil {
		log.Fatal("audience seed is unavailable")
	}

	previewHandler := audience.NewDemoPreviewHandler(db, time.Now)
	generateDraft := draft.MockGenerate
	key := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
	if key != "" {
		client := claude.New(key)
		previewHandler = audience.NewPreviewHandler(db, client.GenerateSegment, time.Now)
		generateDraft = client.GenerateDraft
	}
	mux := http.NewServeMux()
	workspace.Register(mux, db, key != "")
	mux.Handle("POST /api/drafts", draft.NewHandler(generateDraft))
	mux.Handle("POST /api/audience/preview", previewHandler)
	approvals := approval.NewHandler(db)
	mux.Handle("POST /api/approvals", approvals)
	mux.HandleFunc("POST /api/approvals/check", approvals.Check)
	deliveries := delivery.NewHandler(db, approvals, provider.Send)
	deliveries.Register(mux)
	if err := deliveries.Recover(startup); err != nil {
		log.Fatal("delivery recovery is unavailable")
	}
	cancel()
	go deliveries.Run(context.Background())
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
