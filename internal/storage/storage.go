package storage

import (
	"running-log-service/internal/models"
)

// Store defines the interface for run storage operations
type Store interface {
	// Create a new run
	CreateRun(run *models.Run) error

	// Get all runs for a user
	GetRuns(userID string) ([]*models.Run, error)

	// Get a specific run by ID
	GetRun(id string) (*models.Run, error)

	// Update an existing run
	UpdateRun(run *models.Run) error

	// Delete a run
	DeleteRun(id string) error

	// Get summary statistics for a user
	GetSummary(userID string) (*models.RunSummary, error)
}



