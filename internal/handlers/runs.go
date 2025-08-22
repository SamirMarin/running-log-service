package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"running-log-service/internal/models"
	"running-log-service/internal/storage"
)

// RunHandler handles HTTP requests for run operations
type RunHandler struct {
	store storage.Store
}

// NewRunHandler creates a new run handler
func NewRunHandler(store storage.Store) *RunHandler {
	return &RunHandler{store: store}
}

// HandleRuns handles GET /api/runs and POST /api/runs
func (h *RunHandler) HandleRuns(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getRuns(w, r)
	case http.MethodPost:
		h.createRun(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleRun handles GET, PUT, DELETE /api/runs/{id}
func (h *RunHandler) HandleRun(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	runID := pathParts[2]

	switch r.Method {
	case http.MethodGet:
		h.getRun(w, r, runID)
	case http.MethodPut:
		h.updateRun(w, r, runID)
	case http.MethodDelete:
		h.deleteRun(w, r, runID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleSummary handles GET /api/runs/summary
func (h *RunHandler) HandleSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// For prototype, use default user ID
	userID := "default-user"

	summary, err := h.store.GetSummary(userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting summary: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// getRuns retrieves all runs for a user
func (h *RunHandler) getRuns(w http.ResponseWriter, r *http.Request) {
	// For prototype, use default user ID
	userID := "default-user"

	runs, err := h.store.GetRuns(userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting runs: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(runs)
}

// getRun retrieves a specific run by ID
func (h *RunHandler) getRun(w http.ResponseWriter, r *http.Request, runID string) {
	run, err := h.store.GetRun(runID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting run: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(run)
}

// createRun creates a new run
func (h *RunHandler) createRun(w http.ResponseWriter, r *http.Request) {
	var req models.RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Parse date
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid date format: %v", err), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if req.Distance <= 0 {
		http.Error(w, "Distance must be positive", http.StatusBadRequest)
		return
	}

	// Create run
	run := &models.Run{
		UserID:      "default-user", // For prototype
		Date:        date,
		Title:       req.Title,
		Distance:    req.Distance,
		Unit:        req.Unit,
		Description: req.Description,
	}

	if err := h.store.CreateRun(run); err != nil {
		http.Error(w, fmt.Sprintf("Error creating run: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(run)
}

// updateRun updates an existing run
func (h *RunHandler) updateRun(w http.ResponseWriter, r *http.Request, runID string) {
	// Get existing run
	existingRun, err := h.store.GetRun(runID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Run not found: %v", err), http.StatusNotFound)
		return
	}

	var req models.RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Parse date if provided
	if req.Date != "" {
		date, err := time.Parse("2006-01-02", req.Date)
		if err != nil {
			http.Error(w, fmt.Sprintf("Invalid date format: %v", err), http.StatusBadRequest)
			return
		}
		existingRun.Date = date
	}

	// Update fields if provided
	if req.Title != "" {
		existingRun.Title = req.Title
	}
	if req.Distance > 0 {
		existingRun.Distance = req.Distance
	}
	if req.Unit != "" {
		existingRun.Unit = req.Unit
	}
	if req.Description != "" {
		existingRun.Description = req.Description
	}

	// Update timestamps
	existingRun.UpdatedAt = time.Now()

	if err := h.store.UpdateRun(existingRun); err != nil {
		http.Error(w, fmt.Sprintf("Error updating run: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(existingRun)
}

// deleteRun deletes a run
func (h *RunHandler) deleteRun(w http.ResponseWriter, r *http.Request, runID string) {
	if err := h.store.DeleteRun(runID); err != nil {
		http.Error(w, fmt.Sprintf("Error deleting run: %v", err), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
