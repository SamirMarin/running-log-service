package models

import (
	"time"
)

// DistanceUnit represents the unit of measurement for distance
type DistanceUnit string

const (
	Kilometers DistanceUnit = "km"
	Miles      DistanceUnit = "mi"
)

// Run represents a single running log entry
type Run struct {
	ID          string       `json:"id"`
	UserID      string       `json:"user_id"`
	Date        time.Time    `json:"date"`
	Title       string       `json:"title"`
	Distance    float64      `json:"distance"`
	Unit        DistanceUnit `json:"unit"`
	Description string       `json:"description"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// RunRequest represents the request payload for creating/updating a run
type RunRequest struct {
	Date        string       `json:"date"`
	Title       string       `json:"title"`
	Distance    float64      `json:"distance"`
	Unit        DistanceUnit `json:"unit"`
	Description string       `json:"description"`
}

// RunSummary represents aggregated statistics for runs
type RunSummary struct {
	Total     float64 `json:"total_km"`
	Last7Days float64 `json:"last_7_days_km"`
	ThisMonth float64 `json:"this_month_km"`
}



