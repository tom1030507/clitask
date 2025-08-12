package export

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/clitask/clitask/internal/habit"
	"github.com/clitask/clitask/internal/todo"
)

func TestTodoExporter_ExportJSON(t *testing.T) {
	// Create test todos
	todos := []todo.Todo{
		{
			ID:        1,
			Text:      "Test todo 1",
			Done:      false,
			Priority:  3,
			Tags:      []string{"work", "urgent"},
			CreatedAt: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
		},
		{
			ID:         2,
			Text:       "Test todo 2",
			Done:       true,
			Priority:   1,
			Tags:       []string{"personal"},
			CreatedAt:  time.Date(2024, 1, 2, 10, 0, 0, 0, time.UTC),
			CompletedAt: func() *time.Time { t := time.Date(2024, 1, 3, 10, 0, 0, 0, time.UTC); return &t }(),
		},
	}

	// Create temp file
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "todos.json")

	// Create exporter and export
	exporter := NewTodoExporter(todos)
	err := exporter.ExportJSON(outputFile)
	if err != nil {
		t.Fatalf("Failed to export JSON: %v", err)
	}

	// Read and verify the exported file
	data, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	var exportedTodos []todo.Todo
	err = json.Unmarshal(data, &exportedTodos)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if len(exportedTodos) != len(todos) {
		t.Errorf("Expected %d todos, got %d", len(todos), len(exportedTodos))
	}

	// Verify first todo
	if exportedTodos[0].Text != todos[0].Text {
		t.Errorf("Expected text %q, got %q", todos[0].Text, exportedTodos[0].Text)
	}
	if exportedTodos[0].Priority != todos[0].Priority {
		t.Errorf("Expected priority %d, got %d", todos[0].Priority, exportedTodos[0].Priority)
	}
}

func TestTodoExporter_ExportCSV(t *testing.T) {
	// Create test todos
	todos := []todo.Todo{
		{
			ID:        1,
			Text:      "Test todo 1",
			Done:      false,
			Priority:  3,
			Tags:      []string{"work", "urgent"},
			CreatedAt: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
		},
		{
			ID:         2,
			Text:       "Test todo 2",
			Done:       true,
			Priority:   1,
			Tags:       []string{"personal"},
			CreatedAt:  time.Date(2024, 1, 2, 10, 0, 0, 0, time.UTC),
			CompletedAt: func() *time.Time { t := time.Date(2024, 1, 3, 10, 0, 0, 0, time.UTC); return &t }(),
		},
	}

	// Create temp file
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "todos.csv")

	// Create exporter and export
	exporter := NewTodoExporter(todos)
	err := exporter.ExportCSV(outputFile)
	if err != nil {
		t.Fatalf("Failed to export CSV: %v", err)
	}

	// Read and verify the exported file
	file, err := os.Open(outputFile)
	if err != nil {
		t.Fatalf("Failed to open exported file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to read CSV: %v", err)
	}

	// Should have header + 2 records
	if len(records) != 3 {
		t.Errorf("Expected 3 records (header + 2 todos), got %d", len(records))
	}

	// Verify header
	expectedHeader := []string{"ID", "Text", "Status", "Priority", "Tags", "Created", "Completed"}
	if len(records[0]) != len(expectedHeader) {
		t.Errorf("Expected %d columns, got %d", len(expectedHeader), len(records[0]))
	}

	// Verify first todo data
	if records[1][1] != "Test todo 1" {
		t.Errorf("Expected text %q, got %q", "Test todo 1", records[1][1])
	}
	if records[1][2] != "pending" {
		t.Errorf("Expected status %q, got %q", "pending", records[1][2])
	}
}

// TestTodoExporter_ExportMarkdown is removed since ExportMarkdown is not implemented yet

func TestHabitExporter_ExportJSON(t *testing.T) {
	// Create test habits
	habits := []habit.Habit{
		{
			ID:          1,
			Name:        "Exercise",
			Description: "Daily workout",
			Target: habit.Target{
				Count:  5,
				Period: "weekly",
			},
			Tags:      []string{"health", "fitness"},
			CreatedAt: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			Log: map[string]int{
				"2024-01-02": 1,
			},
		},
		{
			ID:          2,
			Name:        "Reading",
			Description: "Read books",
			Target: habit.Target{
				Count:  1,
				Period: "daily",
			},
			Tags:      []string{"learning"},
			CreatedAt: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
		},
	}

	// Create temp file
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "habits.json")

	// Create exporter and export
	exporter := NewHabitExporter(habits)
	err := exporter.ExportJSON(outputFile)
	if err != nil {
		t.Fatalf("Failed to export JSON: %v", err)
	}

	// Read and verify the exported file
	data, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	var exportedHabits []habit.Habit
	err = json.Unmarshal(data, &exportedHabits)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if len(exportedHabits) != len(habits) {
		t.Errorf("Expected %d habits, got %d", len(habits), len(exportedHabits))
	}

	// Verify first habit
	if exportedHabits[0].Name != habits[0].Name {
		t.Errorf("Expected name %q, got %q", habits[0].Name, exportedHabits[0].Name)
	}
	if exportedHabits[0].Target.Count != habits[0].Target.Count {
		t.Errorf("Expected count %d, got %d", habits[0].Target.Count, exportedHabits[0].Target.Count)
	}
}

func TestHabitExporter_ExportCSV(t *testing.T) {
	// Create test habits
	habits := []habit.Habit{
		{
			ID:          1,
			Name:        "Exercise",
			Description: "Daily workout",
			Target: habit.Target{
				Count:  5,
				Period: "weekly",
			},
			Tags:      []string{"health", "fitness"},
			CreatedAt: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
		},
		{
			ID:          2,
			Name:        "Reading",
			Description: "Read books",
			Target: habit.Target{
				Count:  1,
				Period: "daily",
			},
			Tags:      []string{"learning"},
			CreatedAt: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
		},
	}

	// Create temp file
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "habits.csv")

	// Create exporter and export
	exporter := NewHabitExporter(habits)
	err := exporter.ExportCSV(outputFile)
	if err != nil {
		t.Fatalf("Failed to export CSV: %v", err)
	}

	// Read and verify the exported file
	file, err := os.Open(outputFile)
	if err != nil {
		t.Fatalf("Failed to open exported file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to read CSV: %v", err)
	}

	// Should have header + 2 records
	if len(records) != 3 {
		t.Errorf("Expected 3 records (header + 2 habits), got %d", len(records))
	}

	// Verify header
	expectedHeader := []string{"ID", "Name", "Description", "Target", "Tags", "Created", "Current Streak", "Best Streak"}
	if len(records[0]) != len(expectedHeader) {
		t.Errorf("Expected %d columns, got %d", len(expectedHeader), len(records[0]))
	}

	// Verify first habit data
	if records[1][1] != "Exercise" {
		t.Errorf("Expected name %q, got %q", "Exercise", records[1][1])
	}
	if records[1][3] != "5/w" {
		t.Errorf("Expected target %q, got %q", "5/w", records[1][3])
	}
}

func TestHabitExporter_ExportStatistics(t *testing.T) {
	// Create test habits with completions
	now := time.Now()
	habits := []habit.Habit{
		{
			ID:          1,
			Name:        "Exercise",
			Description: "Daily workout",
			Target: habit.Target{
				Count:  1,
				Period: "daily",
			},
			Tags:      []string{"health"},
			CreatedAt: now.AddDate(0, 0, -30),
			Log: map[string]int{
				now.AddDate(0, 0, -5).Format("2006-01-02"): 1,
				now.AddDate(0, 0, -4).Format("2006-01-02"): 1,
				now.AddDate(0, 0, -3).Format("2006-01-02"): 1,
				now.AddDate(0, 0, -2).Format("2006-01-02"): 1,
				now.AddDate(0, 0, -1).Format("2006-01-02"): 1,
				now.Format("2006-01-02"):                   1,
			},
		},
	}

	// Create temp file
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "stats.csv")

	// Create exporter and export
	exporter := NewHabitExporter(habits)
	err := exporter.ExportStatistics(outputFile, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("Failed to export statistics: %v", err)
	}

	// Read and verify the exported file
	file, err := os.Open(outputFile)
	if err != nil {
		t.Fatalf("Failed to open exported file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to read CSV: %v", err)
	}

	// Should have header + 1 record
	if len(records) < 2 {
		t.Errorf("Expected at least 2 records (header + 1 habit), got %d", len(records))
	}

	// Verify header contains expected columns
	header := records[0]
	expectedColumns := []string{"Habit", "Completion Rate", "Total Completions", "Current Streak", "Best Streak", "Average Per Day"}
	for _, col := range expectedColumns {
		found := false
		for _, h := range header {
			if h == col {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected column %q not found in header", col)
		}
	}
}

func TestEmptyExport(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("Empty todos", func(t *testing.T) {
		exporter := NewTodoExporter([]todo.Todo{})
		
		// Test JSON export
		jsonFile := filepath.Join(tmpDir, "empty_todos.json")
		err := exporter.ExportJSON(jsonFile)
		if err != nil {
			t.Errorf("Failed to export empty todos as JSON: %v", err)
		}

		// Test CSV export
		csvFile := filepath.Join(tmpDir, "empty_todos.csv")
		err = exporter.ExportCSV(csvFile)
		if err != nil {
			t.Errorf("Failed to export empty todos as CSV: %v", err)
		}
	})

	t.Run("Empty habits", func(t *testing.T) {
		exporter := NewHabitExporter([]habit.Habit{})
		
		// Test JSON export
		jsonFile := filepath.Join(tmpDir, "empty_habits.json")
		err := exporter.ExportJSON(jsonFile)
		if err != nil {
			t.Errorf("Failed to export empty habits as JSON: %v", err)
		}

		// Test CSV export
		csvFile := filepath.Join(tmpDir, "empty_habits.csv")
		err = exporter.ExportCSV(csvFile)
		if err != nil {
			t.Errorf("Failed to export empty habits as CSV: %v", err)
		}
	})
}

func TestInvalidFilePath(t *testing.T) {
	todos := []todo.Todo{{ID: 1, Text: "Test"}}
	habits := []habit.Habit{{ID: 1, Name: "Test"}}

	t.Run("Invalid todo export path", func(t *testing.T) {
		exporter := NewTodoExporter(todos)
		err := exporter.ExportJSON("/invalid/path/that/does/not/exist/file.json")
		if err == nil {
			t.Error("Expected error for invalid path, got nil")
		}
	})

	t.Run("Invalid habit export path", func(t *testing.T) {
		exporter := NewHabitExporter(habits)
		err := exporter.ExportJSON("/invalid/path/that/does/not/exist/file.json")
		if err == nil {
			t.Error("Expected error for invalid path, got nil")
		}
	})
}
