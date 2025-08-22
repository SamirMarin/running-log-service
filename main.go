package main

import (
	"log"
	"net/http"

	"running-log-service/internal/handlers"
	"running-log-service/internal/middleware"
	"running-log-service/internal/storage"
)

func main() {
	// Initialize in-memory storage with dummy data
	store := storage.NewInMemoryStore()

	// Initialize handlers
	runHandler := handlers.NewRunHandler(store)

	// Create a new mux for better route handling
	mux := http.NewServeMux()

	// Setup routes
	mux.HandleFunc("/api/runs", runHandler.HandleRuns)
	mux.HandleFunc("/api/runs/", runHandler.HandleRun)
	mux.HandleFunc("/api/runs/summary", runHandler.HandleSummary)

	// Wrap all routes with CORS middleware
	handler := middleware.CORS(mux)

	// Start server
	log.Println("Starting Running Log Service on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
