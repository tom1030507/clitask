package export

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/clitask/clitask/internal/habit"
	"github.com/clitask/clitask/internal/todo"
)

// TodoExporter handles exporting todos to various formats
type TodoExporter struct {
	todos []todo.Todo
}

// NewTodoExporter creates a new todo exporter
func NewTodoExporter(todos []todo.Todo) *TodoExporter {
	return &TodoExporter{todos: todos}
}

// ExportJSON exports todos to JSON format
func (e *TodoExporter) ExportJSON(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(e.todos); err != nil {
		return fmt.Errorf("failed to encode todos: %w", err)
	}

	return nil
}

// ExportCSV exports todos to CSV format
func (e *TodoExporter) ExportCSV(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Text", "Done", "Priority", "Tags", "Created", "Due", "Completed"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write todos
	for _, t := range e.todos {
		record := []string{
			strconv.FormatUint(t.ID, 10),
			t.Text,
			strconv.FormatBool(t.Done),
			strconv.Itoa(t.Priority),
			strings.Join(t.Tags, ";"),
			t.CreatedAt.Format(time.RFC3339),
			formatTimePtr(t.DueAt),
			formatTimePtr(t.CompletedAt),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	return nil
}

// HabitExporter handles exporting habits to various formats
type HabitExporter struct {
	habits []habit.Habit
}

// NewHabitExporter creates a new habit exporter
func NewHabitExporter(habits []habit.Habit) *HabitExporter {
	return &HabitExporter{habits: habits}
}

// ExportJSON exports habits to JSON format
func (e *HabitExporter) ExportJSON(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(e.habits); err != nil {
		return fmt.Errorf("failed to encode habits: %w", err)
	}

	return nil
}

// ExportCSV exports habits to CSV format
func (e *HabitExporter) ExportCSV(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Name", "Description", "Target", "Tags", "Created", "Current Streak", "Best Streak", "Total Completions"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write habits
	for _, h := range e.habits {
		totalCompletions := 0
		for _, count := range h.Log {
			totalCompletions += count
		}

		record := []string{
			strconv.FormatUint(h.ID, 10),
			h.Name,
			h.Description,
			fmt.Sprintf("%d/%s", h.Target.Count, h.Target.Period),
			strings.Join(h.Tags, ";"),
			h.CreatedAt.Format(time.RFC3339),
			strconv.Itoa(h.StreakCache.Current),
			strconv.Itoa(h.StreakCache.Best),
			strconv.Itoa(totalCompletions),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	return nil
}

// ExportStatistics exports habit statistics to CSV
func (e *HabitExporter) ExportStatistics(filename string, duration time.Duration) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"Habit", "Date", "Completions", "Target Met"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	endDate := time.Now()
	startDate := endDate.Add(-duration)

	// Write daily statistics for each habit
	for _, h := range e.habits {
		for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
			dateStr := d.Format("2006-01-02")
			completions := h.GetCompletionForDate(d)
			targetMet := h.IsCompletedForDate(d)

			record := []string{
				h.Name,
				dateStr,
				strconv.Itoa(completions),
				strconv.FormatBool(targetMet),
			}
			if err := writer.Write(record); err != nil {
				return fmt.Errorf("failed to write record: %w", err)
			}
		}
	}

	return nil
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}
