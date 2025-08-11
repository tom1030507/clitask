package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/clitask/clitask/internal/habit"
	"github.com/clitask/clitask/internal/todo"
)

// JSONStorage implements Storage interface using JSON files
type JSONStorage struct {
	dataDir   string
	todoFile  string
	habitFile string
	mu        sync.RWMutex
}

// NewJSONStorage creates a new JSON storage instance
func NewJSONStorage(dataDir string) (*JSONStorage, error) {
	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	return &JSONStorage{
		dataDir:   dataDir,
		todoFile:  filepath.Join(dataDir, "todos.json"),
		habitFile: filepath.Join(dataDir, "habits.json"),
	}, nil
}

// LoadTodos loads todos from JSON file
func (j *JSONStorage) LoadTodos() ([]todo.Todo, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()

	// Check if file exists
	if _, err := os.Stat(j.todoFile); os.IsNotExist(err) {
		// Return empty slice if file doesn't exist
		return []todo.Todo{}, nil
	}

	file, err := os.Open(j.todoFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open todo file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read todo file: %w", err)
	}

	// Handle empty file
	if len(data) == 0 {
		return []todo.Todo{}, nil
	}

	var todos []todo.Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, fmt.Errorf("failed to unmarshal todos: %w", err)
	}

	return todos, nil
}

// SaveTodos saves todos to JSON file
func (j *JSONStorage) SaveTodos(todos []todo.Todo) error {
	j.mu.Lock()
	defer j.mu.Unlock()

	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal todos: %w", err)
	}

	// Write to temporary file first for atomic operation
	tmpFile := j.todoFile + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write todo file: %w", err)
	}

	// Rename temporary file to actual file (atomic on most systems)
	if err := os.Rename(tmpFile, j.todoFile); err != nil {
		// Try to clean up temporary file
		os.Remove(tmpFile)
		return fmt.Errorf("failed to save todo file: %w", err)
	}

	return nil
}

// LoadHabits loads habits from JSON file
func (j *JSONStorage) LoadHabits() ([]habit.Habit, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()

	// Check if file exists
	if _, err := os.Stat(j.habitFile); os.IsNotExist(err) {
		// Return empty slice if file doesn't exist
		return []habit.Habit{}, nil
	}

	file, err := os.Open(j.habitFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open habit file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read habit file: %w", err)
	}

	// Handle empty file
	if len(data) == 0 {
		return []habit.Habit{}, nil
	}

	var habits []habit.Habit
	if err := json.Unmarshal(data, &habits); err != nil {
		return nil, fmt.Errorf("failed to unmarshal habits: %w", err)
	}

	return habits, nil
}

// SaveHabits saves habits to JSON file
func (j *JSONStorage) SaveHabits(habits []habit.Habit) error {
	j.mu.Lock()
	defer j.mu.Unlock()

	data, err := json.MarshalIndent(habits, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal habits: %w", err)
	}

	// Write to temporary file first for atomic operation
	tmpFile := j.habitFile + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write habit file: %w", err)
	}

	// Rename temporary file to actual file (atomic on most systems)
	if err := os.Rename(tmpFile, j.habitFile); err != nil {
		// Try to clean up temporary file
		os.Remove(tmpFile)
		return fmt.Errorf("failed to save habit file: %w", err)
	}

	return nil
}

// Close closes the storage (no-op for JSON storage)
func (j *JSONStorage) Close() error {
	return nil
}
