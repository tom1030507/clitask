package habit

import (
	"time"
)

// TargetPeriod represents the period for a habit target
type TargetPeriod string

const (
	Daily   TargetPeriod = "daily"
	Weekly  TargetPeriod = "weekly"
	Monthly TargetPeriod = "monthly"
)

// Target represents a habit target
type Target struct {
	Period TargetPeriod `json:"period"`
	Count  int          `json:"count"`
}

// Habit represents a habit to track
type Habit struct {
	ID          uint64            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Target      Target            `json:"target"`
	CreatedAt   time.Time         `json:"created_at"`
	Log         map[string]int    `json:"log"` // date (YYYY-MM-DD) -> count
	StreakCache StreakCache       `json:"streak_cache"`
}

// StreakCache stores streak information
type StreakCache struct {
	Current int       `json:"current"`
	Best    int       `json:"best"`
	LastDate time.Time `json:"last_date,omitempty"`
}

// Habits represents a collection of habits
type Habits []Habit

// NewHabit creates a new habit
func NewHabit(name string) *Habit {
	return &Habit{
		ID:        generateID(),
		Name:      name,
		Target:    Target{Period: Daily, Count: 1},
		CreatedAt: time.Now(),
		Log:       make(map[string]int),
		StreakCache: StreakCache{
			Current: 0,
			Best:    0,
		},
	}
}

// Check marks a habit as done for a specific date
func (h *Habit) Check(date time.Time, count int) {
	dateStr := date.Format("2006-01-02")
	if _, exists := h.Log[dateStr]; !exists {
		h.Log[dateStr] = 0
	}
	h.Log[dateStr] += count
	h.updateStreak()
}

// Uncheck removes or reduces a habit check for a specific date
func (h *Habit) Uncheck(date time.Time, count int) {
	dateStr := date.Format("2006-01-02")
	if val, exists := h.Log[dateStr]; exists {
		newVal := val - count
		if newVal <= 0 {
			delete(h.Log, dateStr)
		} else {
			h.Log[dateStr] = newVal
		}
		h.updateStreak()
	}
}

// GetCompletionForDate returns the completion count for a specific date
func (h *Habit) GetCompletionForDate(date time.Time) int {
	dateStr := date.Format("2006-01-02")
	return h.Log[dateStr]
}

// IsCompletedForDate checks if the habit target is met for a specific date
func (h *Habit) IsCompletedForDate(date time.Time) bool {
	count := h.GetCompletionForDate(date)
	switch h.Target.Period {
	case Daily:
		return count >= h.Target.Count
	case Weekly:
		return h.getWeeklyCount(date) >= h.Target.Count
	case Monthly:
		return h.getMonthlyCount(date) >= h.Target.Count
	default:
		return false
	}
}

func (h *Habit) getWeeklyCount(date time.Time) int {
	weekStart := date.AddDate(0, 0, -int(date.Weekday()))
	count := 0
	for i := 0; i < 7; i++ {
		day := weekStart.AddDate(0, 0, i)
		count += h.GetCompletionForDate(day)
	}
	return count
}

func (h *Habit) getMonthlyCount(date time.Time) int {
	year, month, _ := date.Date()
	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, date.Location())
	lastDay := firstDay.AddDate(0, 1, -1)
	
	count := 0
	for d := firstDay; !d.After(lastDay); d = d.AddDate(0, 0, 1) {
		count += h.GetCompletionForDate(d)
	}
	return count
}

// updateStreak recalculates the current and best streak
func (h *Habit) updateStreak() {
	if len(h.Log) == 0 {
		h.StreakCache.Current = 0
		return
	}

	// Find all dates and sort them
	dates := make([]time.Time, 0, len(h.Log))
	for dateStr := range h.Log {
		if date, err := time.Parse("2006-01-02", dateStr); err == nil {
			dates = append(dates, date)
		}
	}

	// Sort dates
	for i := 0; i < len(dates)-1; i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[i].After(dates[j]) {
				dates[i], dates[j] = dates[j], dates[i]
			}
		}
	}

	// Calculate streaks
	currentStreak := 0
	longestStreak := 0
	tempStreak := 1
	
	for i := 1; i < len(dates); i++ {
		diff := dates[i].Sub(dates[i-1]).Hours() / 24
		if diff == 1 {
			tempStreak++
		} else {
			if tempStreak > longestStreak {
				longestStreak = tempStreak
			}
			tempStreak = 1
		}
	}
	
	if tempStreak > longestStreak {
		longestStreak = tempStreak
	}
	
	// Check if current streak includes today or yesterday
	today := time.Now().Truncate(24 * time.Hour)
	yesterday := today.AddDate(0, 0, -1)
	
	if len(dates) > 0 {
		lastDate := dates[len(dates)-1].Truncate(24 * time.Hour)
		if lastDate.Equal(today) || lastDate.Equal(yesterday) {
			// Count backwards from the last date
			currentStreak = 1
			for i := len(dates) - 2; i >= 0; i-- {
				diff := dates[i+1].Sub(dates[i]).Hours() / 24
				if diff == 1 {
					currentStreak++
				} else {
					break
				}
			}
		}
	}
	
	h.StreakCache.Current = currentStreak
	if longestStreak > h.StreakCache.Best {
		h.StreakCache.Best = longestStreak
	}
	if len(dates) > 0 {
		h.StreakCache.LastDate = dates[len(dates)-1]
	}
}

var lastID uint64

func generateID() uint64 {
	lastID++
	return uint64(time.Now().Unix())*1000 + lastID
}
