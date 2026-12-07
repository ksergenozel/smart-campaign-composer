package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/delivery"
	"smart-campaign-composer/backend/internal/draft"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("POST /api/drafts", draft.NewHandler(draft.MockGenerate))
	users, now := audience.DemoData()
	mux.Handle("POST /api/audience/preview", audience.NewDemoHandler(users, now))
	approvals := approval.NewHandler()
	mux.Handle("POST /api/approvals", approvals)
	deliveries := delivery.NewHandler(approvals, users, now, delivery.MockSend)
	deliveries.Register(mux)
	go deliveries.Run(context.Background())
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
