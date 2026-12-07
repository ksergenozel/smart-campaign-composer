package main

import (
	"log"
	"net/http"
	"time"

	"smart-campaign-composer/backend/internal/draft"
)

func main() {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           draft.NewHandler(draft.MockGenerate),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
