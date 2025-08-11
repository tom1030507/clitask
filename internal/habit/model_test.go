package habit

import (
	"testing"
	"time"
)

func TestNewHabit(t *testing.T) {
	name := "Test habit"
	habit := NewHabit(name)

	if habit == nil {
		t.Fatal("NewHabit returned nil")
	}

	if habit.Name != name {
		t.Errorf("Expected name %s, got %s", name, habit.Name)
	}

	if habit.ID == 0 {
		t.Error("Habit ID should not be 0")
	}

	if habit.Target.Period != Daily {
		t.Errorf("Expected default period Daily, got %s", habit.Target.Period)
	}

	if habit.Target.Count != 1 {
		t.Errorf("Expected default count 1, got %d", habit.Target.Count)
	}

	if habit.Log == nil {
		t.Error("Log map should be initialized")
	}

	if habit.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

func TestHabitCheck(t *testing.T) {
	habit := NewHabit("Test habit")
	date := time.Date(2025, 8, 12, 0, 0, 0, 0, time.UTC)
	
	habit.Check(date, 1)
	
	count := habit.GetCompletionForDate(date)
	if count != 1 {
		t.Errorf("Expected count 1, got %d", count)
	}

	// Check again
	habit.Check(date, 2)
	count = habit.GetCompletionForDate(date)
	if count != 3 {
		t.Errorf("Expected count 3, got %d", count)
	}
}

func TestHabitUncheck(t *testing.T) {
	habit := NewHabit("Test habit")
	date := time.Date(2025, 8, 12, 0, 0, 0, 0, time.UTC)
	
	habit.Check(date, 5)
	
	habit.Uncheck(date, 2)
	count := habit.GetCompletionForDate(date)
	if count != 3 {
		t.Errorf("Expected count 3 after uncheck, got %d", count)
	}

	// Uncheck more than available
	habit.Uncheck(date, 5)
	count = habit.GetCompletionForDate(date)
	if count != 0 {
		t.Errorf("Expected count 0 after full uncheck, got %d", count)
	}
}

func TestHabitIsCompletedForDate(t *testing.T) {
	tests := []struct {
		name       string
		target     Target
		checkCount int
		expected   bool
	}{
		{
			name:       "Daily target met",
			target:     Target{Period: Daily, Count: 1},
			checkCount: 1,
			expected:   true,
		},
		{
			name:       "Daily target not met",
			target:     Target{Period: Daily, Count: 2},
			checkCount: 1,
			expected:   false,
		},
		{
			name:       "Daily target exceeded",
			target:     Target{Period: Daily, Count: 1},
			checkCount: 3,
			expected:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			habit := NewHabit("Test habit")
			habit.Target = tt.target
			date := time.Date(2025, 8, 12, 0, 0, 0, 0, time.UTC)
			
			if tt.checkCount > 0 {
				habit.Check(date, tt.checkCount)
			}
			
			result := habit.IsCompletedForDate(date)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestHabitStreak(t *testing.T) {
	habit := NewHabit("Test habit")
	
	// Check consecutive days
	baseDate := time.Now().Truncate(24 * time.Hour)
	for i := -4; i <= 0; i++ {
		date := baseDate.AddDate(0, 0, i)
		habit.Check(date, 1)
	}
	
	// Should have a 5-day streak
	if habit.StreakCache.Current != 5 {
		t.Errorf("Expected current streak 5, got %d", habit.StreakCache.Current)
	}
	
	if habit.StreakCache.Best < 5 {
		t.Errorf("Expected best streak at least 5, got %d", habit.StreakCache.Best)
	}
}

func TestHabitWeeklyTarget(t *testing.T) {
	habit := NewHabit("Test habit")
	habit.Target = Target{Period: Weekly, Count: 3}
	
	// Get the start of the week (Monday)
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday())+1)
	
	// Check twice this week
	habit.Check(weekStart, 1)
	habit.Check(weekStart.AddDate(0, 0, 2), 1)
	
	// Should not be complete yet
	if habit.IsCompletedForDate(now) {
		t.Error("Weekly target should not be met with 2 checks when target is 3")
	}
	
	// Check one more time
	habit.Check(weekStart.AddDate(0, 0, 4), 1)
	
	// Should be complete now
	if !habit.IsCompletedForDate(now) {
		t.Error("Weekly target should be met with 3 checks")
	}
}
