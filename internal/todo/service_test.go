package todo

import (
	"testing"
	"time"
)

// MockStorage implements the Storage interface for testing
type MockStorage struct {
	todos []Todo
	err   error
}

func (m *MockStorage) LoadTodos() ([]Todo, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.todos, nil
}

func (m *MockStorage) SaveTodos(todos []Todo) error {
	if m.err != nil {
		return m.err
	}
	m.todos = todos
	return nil
}

func TestServiceAdd(t *testing.T) {
	storage := &MockStorage{todos: []Todo{}}
	service := NewService(storage)

	tags := []string{"test", "important"}
	priority := 1
	dueDate := time.Now().Add(24 * time.Hour)

	todo, err := service.Add("Test todo", tags, priority, &dueDate)
	if err != nil {
		t.Fatalf("Failed to add todo: %v", err)
	}

	if todo.Text != "Test todo" {
		t.Errorf("Expected text 'Test todo', got '%s'", todo.Text)
	}

	if len(todo.Tags) != 2 {
		t.Errorf("Expected 2 tags, got %d", len(todo.Tags))
	}

	if todo.Priority != priority {
		t.Errorf("Expected priority %d, got %d", priority, todo.Priority)
	}

	if todo.DueAt == nil || !todo.DueAt.Equal(dueDate) {
		t.Error("Due date not set correctly")
	}

	// Check that todo was saved
	if len(storage.todos) != 1 {
		t.Errorf("Expected 1 todo in storage, got %d", len(storage.todos))
	}
}

func TestServiceList(t *testing.T) {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)

	todos := []Todo{
		{ID: 1, Text: "Todo 1", Done: false, Tags: []string{"work"}, Priority: 1, CreatedAt: yesterday},
		{ID: 2, Text: "Todo 2", Done: true, Tags: []string{"personal"}, Priority: 2, CreatedAt: now},
		{ID: 3, Text: "Todo 3", Done: false, Tags: []string{"work", "urgent"}, Priority: 1, CreatedAt: now},
	}

	storage := &MockStorage{todos: todos}
	service := NewService(storage)

	tests := []struct {
		name     string
		filters  ListFilters
		expected int
	}{
		{
			name:     "All todos",
			filters:  ListFilters{Status: "all"},
			expected: 3,
		},
		{
			name:     "Pending todos",
			filters:  ListFilters{Status: "pending"},
			expected: 2,
		},
		{
			name:     "Done todos",
			filters:  ListFilters{Status: "done"},
			expected: 1,
		},
		{
			name:     "Filter by tag",
			filters:  ListFilters{Tags: []string{"work"}},
			expected: 2,
		},
		{
			name:     "Filter by priority",
			filters:  ListFilters{MinPriority: 2},
			expected: 1,
		},
		{
			name:     "Filter by date after",
			filters:  ListFilters{After: &yesterday},
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.List(tt.filters)
			if err != nil {
				t.Fatalf("Failed to list todos: %v", err)
			}

			if len(result) != tt.expected {
				t.Errorf("Expected %d todos, got %d", tt.expected, len(result))
			}
		})
	}
}

func TestServiceComplete(t *testing.T) {
	todos := []Todo{
		{ID: 1, Text: "Todo 1", Done: false},
		{ID: 2, Text: "Todo 2", Done: false},
	}

	storage := &MockStorage{todos: todos}
	service := NewService(storage)

	err := service.Complete(1)
	if err != nil {
		t.Fatalf("Failed to complete todo: %v", err)
	}

	// Check that todo was marked as done
	if !storage.todos[0].Done {
		t.Error("Todo should be marked as done")
	}

	if storage.todos[0].CompletedAt == nil {
		t.Error("CompletedAt should be set")
	}

	// Check that other todo is not affected
	if storage.todos[1].Done {
		t.Error("Other todo should not be affected")
	}
}

func TestServiceUpdate(t *testing.T) {
	todos := []Todo{
		{ID: 1, Text: "Original text", Priority: 3, Tags: []string{"old"}},
	}

	storage := &MockStorage{todos: todos}
	service := NewService(storage)

	newText := "Updated text"
	newPriority := 1
	updates := UpdateOptions{
		Text:     &newText,
		Priority: &newPriority,
		AddTags:  []string{"new", "important"},
		RemoveTags: []string{"old"},
	}

	err := service.Update(1, updates)
	if err != nil {
		t.Fatalf("Failed to update todo: %v", err)
	}

	updated := storage.todos[0]
	if updated.Text != newText {
		t.Errorf("Expected text '%s', got '%s'", newText, updated.Text)
	}

	if updated.Priority != newPriority {
		t.Errorf("Expected priority %d, got %d", newPriority, updated.Priority)
	}

	// Check tags
	hasNew := false
	hasImportant := false
	hasOld := false
	for _, tag := range updated.Tags {
		if tag == "new" {
			hasNew = true
		}
		if tag == "important" {
			hasImportant = true
		}
		if tag == "old" {
			hasOld = true
		}
	}

	if !hasNew || !hasImportant {
		t.Error("New tags should be added")
	}

	if hasOld {
		t.Error("Old tag should be removed")
	}
}

func TestServiceDelete(t *testing.T) {
	todos := []Todo{
		{ID: 1, Text: "Todo 1"},
		{ID: 2, Text: "Todo 2"},
		{ID: 3, Text: "Todo 3"},
	}

	storage := &MockStorage{todos: todos}
	service := NewService(storage)

	err := service.Delete(2)
	if err != nil {
		t.Fatalf("Failed to delete todo: %v", err)
	}

	if len(storage.todos) != 2 {
		t.Errorf("Expected 2 todos after deletion, got %d", len(storage.todos))
	}

	// Check that the right todo was deleted
	for _, todo := range storage.todos {
		if todo.ID == 2 {
			t.Error("Todo with ID 2 should be deleted")
		}
	}
}

func TestServiceClear(t *testing.T) {
	oldDate := time.Now().AddDate(0, 0, -10)
	recentDate := time.Now().AddDate(0, 0, -1)

	todos := []Todo{
		{ID: 1, Text: "Old todo", Done: false, CreatedAt: oldDate},
		{ID: 2, Text: "Done todo", Done: true, CreatedAt: recentDate},
		{ID: 3, Text: "Recent todo", Done: false, CreatedAt: recentDate},
	}

	tests := []struct {
		name      string
		done      bool
		before    *time.Time
		remaining int
		cleared   int
	}{
		{
			name:      "Clear done todos",
			done:      true,
			before:    nil,
			remaining: 2,
			cleared:   1,
		},
		{
			name:      "Clear old todos",
			done:      false,
			before:    &recentDate,
			remaining: 2,
			cleared:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage := &MockStorage{todos: make([]Todo, len(todos))}
			copy(storage.todos, todos)
			service := NewService(storage)

			count, err := service.Clear(tt.done, tt.before)
			if err != nil {
				t.Fatalf("Failed to clear todos: %v", err)
			}

			if count != tt.cleared {
				t.Errorf("Expected %d cleared, got %d", tt.cleared, count)
			}

			if len(storage.todos) != tt.remaining {
				t.Errorf("Expected %d remaining todos, got %d", tt.remaining, len(storage.todos))
			}
		})
	}
}
