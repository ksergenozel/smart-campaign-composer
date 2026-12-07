package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/delivery"
	"smart-campaign-composer/backend/internal/draft"
	"smart-campaign-composer/backend/internal/storage"
)

func main() {
	startup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := storage.Open(startup, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("database connection is unavailable")
	}
	defer db.Close()
	if err := storage.Migrate(startup, db); err != nil {
		log.Fatal("database schema is unavailable")
	}

	mux := http.NewServeMux()
	mux.Handle("POST /api/drafts", draft.NewHandler(draft.MockGenerate))
	users, now := audience.DemoData()
	mux.Handle("POST /api/audience/preview", audience.NewDemoHandler(users, now))
	approvals := approval.NewHandler(db)
	mux.Handle("POST /api/approvals", approvals)
	deliveries := delivery.NewHandler(db, approvals, users, now, delivery.NewMockProvider(db).Send)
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
