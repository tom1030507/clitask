package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/clitask/clitask/internal/habit"
	"github.com/clitask/clitask/internal/todo"
)

func TestJSONStorage(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()
	
	storage, err := NewJSONStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to create JSON storage: %v", err)
	}
	defer storage.Close()

	t.Run("TodoStorage", func(t *testing.T) {
		// Test empty load
		todos, err := storage.LoadTodos()
		if err != nil {
			t.Fatalf("Failed to load empty todos: %v", err)
		}
		if len(todos) != 0 {
			t.Errorf("Expected 0 todos, got %d", len(todos))
		}

		// Test save and load
		testTodos := []todo.Todo{
			{
				ID:   1,
				Text: "Test todo 1",
				Done: false,
				Tags: []string{"test"},
			},
			{
				ID:   2,
				Text: "Test todo 2",
				Done: true,
				Tags: []string{"test", "done"},
			},
		}

		err = storage.SaveTodos(testTodos)
		if err != nil {
			t.Fatalf("Failed to save todos: %v", err)
		}

		// Verify file was created
		todoFile := filepath.Join(tempDir, "todos.json")
		if _, err := os.Stat(todoFile); os.IsNotExist(err) {
			t.Error("Todo file was not created")
		}

		// Load and verify
		loadedTodos, err := storage.LoadTodos()
		if err != nil {
			t.Fatalf("Failed to load todos: %v", err)
		}

		if len(loadedTodos) != len(testTodos) {
			t.Errorf("Expected %d todos, got %d", len(testTodos), len(loadedTodos))
		}

		for i, todo := range loadedTodos {
			if todo.ID != testTodos[i].ID {
				t.Errorf("Todo %d: expected ID %d, got %d", i, testTodos[i].ID, todo.ID)
			}
			if todo.Text != testTodos[i].Text {
				t.Errorf("Todo %d: expected text %s, got %s", i, testTodos[i].Text, todo.Text)
			}
			if todo.Done != testTodos[i].Done {
				t.Errorf("Todo %d: expected done %v, got %v", i, testTodos[i].Done, todo.Done)
			}
		}
	})

	t.Run("HabitStorage", func(t *testing.T) {
		// Test empty load
		habits, err := storage.LoadHabits()
		if err != nil {
			t.Fatalf("Failed to load empty habits: %v", err)
		}
		if len(habits) != 0 {
			t.Errorf("Expected 0 habits, got %d", len(habits))
		}

		// Test save and load
		testHabits := []habit.Habit{
			{
				ID:   1,
				Name: "Test habit 1",
				Target: habit.Target{
					Period: habit.Daily,
					Count:  1,
				},
				Log: make(map[string]int),
			},
			{
				ID:   2,
				Name: "Test habit 2",
				Target: habit.Target{
					Period: habit.Weekly,
					Count:  3,
				},
				Log: map[string]int{
					"2025-08-12": 1,
				},
			},
		}

		err = storage.SaveHabits(testHabits)
		if err != nil {
			t.Fatalf("Failed to save habits: %v", err)
		}

		// Verify file was created
		habitFile := filepath.Join(tempDir, "habits.json")
		if _, err := os.Stat(habitFile); os.IsNotExist(err) {
			t.Error("Habit file was not created")
		}

		// Load and verify
		loadedHabits, err := storage.LoadHabits()
		if err != nil {
			t.Fatalf("Failed to load habits: %v", err)
		}

		if len(loadedHabits) != len(testHabits) {
			t.Errorf("Expected %d habits, got %d", len(testHabits), len(loadedHabits))
		}

		for i, habit := range loadedHabits {
			if habit.ID != testHabits[i].ID {
				t.Errorf("Habit %d: expected ID %d, got %d", i, testHabits[i].ID, habit.ID)
			}
			if habit.Name != testHabits[i].Name {
				t.Errorf("Habit %d: expected name %s, got %s", i, testHabits[i].Name, habit.Name)
			}
			if habit.Target.Period != testHabits[i].Target.Period {
				t.Errorf("Habit %d: expected period %s, got %s", i, testHabits[i].Target.Period, habit.Target.Period)
			}
			if habit.Target.Count != testHabits[i].Target.Count {
				t.Errorf("Habit %d: expected count %d, got %d", i, testHabits[i].Target.Count, habit.Target.Count)
			}
		}
	})
}

func TestJSONStorageConcurrency(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewJSONStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to create JSON storage: %v", err)
	}
	defer storage.Close()

	// Test concurrent writes don't corrupt data
	done := make(chan bool, 2)
	
	go func() {
		for i := 0; i < 10; i++ {
			todos := []todo.Todo{{ID: uint64(i), Text: "Todo"}}
			storage.SaveTodos(todos)
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 10; i++ {
			habits := []habit.Habit{{ID: uint64(i), Name: "Habit"}}
			storage.SaveHabits(habits)
		}
		done <- true
	}()

	<-done
	<-done

	// Verify files are still valid JSON
	_, err = storage.LoadTodos()
	if err != nil {
		t.Errorf("Failed to load todos after concurrent writes: %v", err)
	}

	_, err = storage.LoadHabits()
	if err != nil {
		t.Errorf("Failed to load habits after concurrent writes: %v", err)
	}
}
