package main

import (
	"log"
	"net/http"
	"time"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/audience"
	"smart-campaign-composer/backend/internal/draft"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("POST /api/drafts", draft.NewHandler(draft.MockGenerate))
	mux.Handle("POST /api/audience/preview", audience.NewDemoHandler())
	mux.Handle("POST /api/approvals", approval.NewHandler())
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
