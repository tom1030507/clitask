package habit

import (
	"fmt"
	"strings"
	"time"
)

// Storage interface for habit operations
type Storage interface {
	LoadHabits() ([]Habit, error)
	SaveHabits(habits []Habit) error
}

// Service handles habit business logic
type Service struct {
	storage Storage
}

// NewService creates a new habit service
func NewService(storage Storage) *Service {
	return &Service{
		storage: storage,
	}
}

// Add creates a new habit
func (s *Service) Add(name, description string, target Target, tags []string) (*Habit, error) {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return nil, fmt.Errorf("failed to load habits: %w", err)
	}

	// Check for duplicate name
	for _, h := range habits {
		if strings.EqualFold(h.Name, name) {
			return nil, fmt.Errorf("habit with name '%s' already exists", name)
		}
	}

	habit := NewHabit(name)
	habit.Description = description
	habit.Target = target
	habit.Tags = tags

	habits = append(habits, *habit)
	
	if err := s.storage.SaveHabits(habits); err != nil {
		return nil, fmt.Errorf("failed to save habits: %w", err)
	}

	return habit, nil
}

// List returns all habits
func (s *Service) List() ([]Habit, error) {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return nil, fmt.Errorf("failed to load habits: %w", err)
	}

	return habits, nil
}

// Check marks a habit as done for a specific date
func (s *Service) Check(id uint64, date time.Time, count int) error {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return fmt.Errorf("failed to load habits: %w", err)
	}

	found := false
	for i := range habits {
		if habits[i].ID == id {
			found = true
			habits[i].Check(date, count)
			break
		}
	}

	if !found {
		return fmt.Errorf("habit with ID %d not found", id)
	}

	return s.storage.SaveHabits(habits)
}

// CheckByName marks a habit as done by name
func (s *Service) CheckByName(name string, date time.Time, count int) error {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return fmt.Errorf("failed to load habits: %w", err)
	}

	found := false
	for i := range habits {
		if strings.EqualFold(habits[i].Name, name) {
			found = true
			habits[i].Check(date, count)
			break
		}
	}

	if !found {
		return fmt.Errorf("habit with name '%s' not found", name)
	}

	return s.storage.SaveHabits(habits)
}

// Uncheck removes or reduces a habit check for a specific date
func (s *Service) Uncheck(id uint64, date time.Time, count int) error {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return fmt.Errorf("failed to load habits: %w", err)
	}

	found := false
	for i := range habits {
		if habits[i].ID == id {
			found = true
			habits[i].Uncheck(date, count)
			break
		}
	}

	if !found {
		return fmt.Errorf("habit with ID %d not found", id)
	}

	return s.storage.SaveHabits(habits)
}

// UncheckByName removes or reduces a habit check by name
func (s *Service) UncheckByName(name string, date time.Time, count int) error {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return fmt.Errorf("failed to load habits: %w", err)
	}

	found := false
	for i := range habits {
		if strings.EqualFold(habits[i].Name, name) {
			found = true
			habits[i].Uncheck(date, count)
			break
		}
	}

	if !found {
		return fmt.Errorf("habit with name '%s' not found", name)
	}

	return s.storage.SaveHabits(habits)
}

// Update modifies an existing habit
func (s *Service) Update(id uint64, updates UpdateOptions) error {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return fmt.Errorf("failed to load habits: %w", err)
	}

	found := false
	for i := range habits {
		if habits[i].ID == id {
			found = true
			
			if updates.Name != nil {
				// Check for duplicate name
				for j, h := range habits {
					if i != j && strings.EqualFold(h.Name, *updates.Name) {
						return fmt.Errorf("habit with name '%s' already exists", *updates.Name)
					}
				}
				habits[i].Name = *updates.Name
			}
			if updates.Description != nil {
				habits[i].Description = *updates.Description
			}
			if updates.Target != nil {
				habits[i].Target = *updates.Target
			}
			if updates.Tags != nil {
				habits[i].Tags = updates.Tags
			}
			
			break
		}
	}

	if !found {
		return fmt.Errorf("habit with ID %d not found", id)
	}

	return s.storage.SaveHabits(habits)
}

// Delete removes a habit
func (s *Service) Delete(id uint64) error {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return fmt.Errorf("failed to load habits: %w", err)
	}

	var filtered []Habit
	found := false
	for _, habit := range habits {
		if habit.ID != id {
			filtered = append(filtered, habit)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("habit with ID %d not found", id)
	}

	return s.storage.SaveHabits(filtered)
}

// GetByID returns a habit by ID
func (s *Service) GetByID(id uint64) (*Habit, error) {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return nil, fmt.Errorf("failed to load habits: %w", err)
	}

	for _, habit := range habits {
		if habit.ID == id {
			return &habit, nil
		}
	}

	return nil, fmt.Errorf("habit with ID %d not found", id)
}

// GetByName returns a habit by name
func (s *Service) GetByName(name string) (*Habit, error) {
	habits, err := s.storage.LoadHabits()
	if err != nil {
		return nil, fmt.Errorf("failed to load habits: %w", err)
	}

	for _, habit := range habits {
		if strings.EqualFold(habit.Name, name) {
			return &habit, nil
		}
	}

	return nil, fmt.Errorf("habit with name '%s' not found", name)
}

// GetStats returns statistics for a habit
func (s *Service) GetStats(id uint64, duration time.Duration) (*Stats, error) {
	habit, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	return s.calculateStats(habit, duration), nil
}

// GetStatsByName returns statistics for a habit by name
func (s *Service) GetStatsByName(name string, duration time.Duration) (*Stats, error) {
	habit, err := s.GetByName(name)
	if err != nil {
		return nil, err
	}

	return s.calculateStats(habit, duration), nil
}

func (s *Service) calculateStats(habit *Habit, duration time.Duration) *Stats {
	stats := &Stats{
		HabitID:       habit.ID,
		HabitName:     habit.Name,
		CurrentStreak: habit.StreakCache.Current,
		BestStreak:    habit.StreakCache.Best,
		DailyLog:      make(map[string]int),
	}

	// Calculate date range
	endDate := time.Now()
	startDate := endDate.Add(-duration)

	totalDays := 0
	completedDays := 0

	// Iterate through each day in the range
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		count := habit.GetCompletionForDate(d)
		
		stats.DailyLog[dateStr] = count
		totalDays++
		
		if habit.IsCompletedForDate(d) {
			completedDays++
		}
	}

	if totalDays > 0 {
		stats.CompletionRate = float64(completedDays) / float64(totalDays) * 100
	}

	return stats
}

// UpdateOptions defines options for updating a habit
type UpdateOptions struct {
	Name        *string
	Description *string
	Target      *Target
	Tags        []string
}

// Stats represents habit statistics
type Stats struct {
	HabitID        uint64
	HabitName      string
	CurrentStreak  int
	BestStreak     int
	CompletionRate float64
	DailyLog       map[string]int // date -> count
}
