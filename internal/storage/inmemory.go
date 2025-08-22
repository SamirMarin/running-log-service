package storage

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"running-log-service/internal/models"
)

// InMemoryStore implements Store interface using in-memory storage
type InMemoryStore struct {
	runs   map[string]*models.Run
	users  map[string][]string // userID -> []runIDs
	mutex  sync.RWMutex
	nextID int
}

// NewInMemoryStore creates a new in-memory store with dummy data
func NewInMemoryStore() *InMemoryStore {
	store := &InMemoryStore{
		runs:   make(map[string]*models.Run),
		users:  make(map[string][]string),
		nextID: 1,
	}

	// Add dummy data for testing
	store.seedDummyData()

	return store
}

// seedDummyData adds sample runs for testing
func (s *InMemoryStore) seedDummyData() {
	// Create a default user ID for prototype
	userID := "default-user"
	s.users[userID] = []string{}

	// Sample runs based on the UI mockup
	sampleRuns := []struct {
		date        string
		title       string
		distance    float64
		unit        models.DistanceUnit
		description string
	}{
		{"2024-04-23", "Morning Run", 5.0, models.Kilometers, "Easy run around the neighborhood"},
		{"2024-04-21", "Long Run", 15.0, models.Kilometers, "Trail run at the park"},
		{"2024-04-19", "Speed Work", 8.0, models.Kilometers, "Intervals on the track"},
		{"2024-04-17", "Recovery Run", 6.0, models.Kilometers, "Easy pace recovery"},
		{"2024-04-15", "Long Run", 20.0, models.Kilometers, "Weekend long run"},
	}

	for _, sample := range sampleRuns {
		date, _ := time.Parse("2006-01-02", sample.date)
		run := &models.Run{
			ID:          strconv.Itoa(s.nextID),
			UserID:      userID,
			Date:        date,
			Title:       sample.title,
			Distance:    sample.distance,
			Unit:        sample.unit,
			Description: sample.description,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		s.runs[run.ID] = run
		s.users[userID] = append(s.users[userID], run.ID)
		s.nextID++
	}
}

func (s *InMemoryStore) CreateRun(run *models.Run) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Generate ID
	run.ID = strconv.Itoa(s.nextID)
	s.nextID++

	// Set timestamps
	now := time.Now()
	run.CreatedAt = now
	run.UpdatedAt = now

	// Store run
	s.runs[run.ID] = run

	// Add to user's runs
	if s.users[run.UserID] == nil {
		s.users[run.UserID] = []string{}
	}
	s.users[run.UserID] = append(s.users[run.UserID], run.ID)

	return nil
}

func (s *InMemoryStore) GetRuns(userID string) ([]*models.Run, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	userRuns := s.users[userID]
	if userRuns == nil {
		return []*models.Run{}, nil
	}

	runs := make([]*models.Run, 0, len(userRuns))
	for _, runID := range userRuns {
		if run, exists := s.runs[runID]; exists {
			runs = append(runs, run)
		}
	}

	return runs, nil
}

func (s *InMemoryStore) GetRun(id string) (*models.Run, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	run, exists := s.runs[id]
	if !exists {
		return nil, fmt.Errorf("run not found: %s", id)
	}

	return run, nil
}

func (s *InMemoryStore) UpdateRun(run *models.Run) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.runs[run.ID]; !exists {
		return fmt.Errorf("run not found: %s", run.ID)
	}

	run.UpdatedAt = time.Now()
	s.runs[run.ID] = run

	return nil
}

func (s *InMemoryStore) DeleteRun(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	run, exists := s.runs[id]
	if !exists {
		return fmt.Errorf("run not found: %s", id)
	}

	// Remove from user's runs
	if userRuns, userExists := s.users[run.UserID]; userExists {
		for i, runID := range userRuns {
			if runID == id {
				s.users[run.UserID] = append(userRuns[:i], userRuns[i+1:]...)
				break
			}
		}
	}

	// Remove run
	delete(s.runs, id)

	return nil
}

func (s *InMemoryStore) GetSummary(userID string) (*models.RunSummary, error) {
	runs, err := s.GetRuns(userID)
	if err != nil {
		return nil, err
	}

	summary := &models.RunSummary{}
	now := time.Now()
	weekAgo := now.AddDate(0, 0, -7)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	for _, run := range runs {
		// Convert all distances to kilometers for summary
		distanceKm := s.convertToKm(run.Distance, run.Unit)
		summary.Total += distanceKm

		// Last 7 days
		if run.Date.After(weekAgo) {
			summary.Last7Days += distanceKm
		}

		// This month
		if run.Date.After(monthStart) {
			summary.ThisMonth += distanceKm
		}
	}

	return summary, nil
}

// convertToKm converts distance from any unit to kilometers
func (s *InMemoryStore) convertToKm(distance float64, unit models.DistanceUnit) float64 {
	switch unit {
	case models.Miles:
		return distance * 1.60934
	case models.Kilometers:
		return distance
	default:
		return distance
	}
}
