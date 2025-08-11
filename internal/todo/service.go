package todo

import (
	"fmt"
	"strings"
	"time"
)

// Storage interface for todo operations
type Storage interface {
	LoadTodos() ([]Todo, error)
	SaveTodos(todos []Todo) error
}

// Service handles todo business logic
type Service struct {
	storage Storage
}

// NewService creates a new todo service
func NewService(storage Storage) *Service {
	return &Service{
		storage: storage,
	}
}

// Add creates a new todo
func (s *Service) Add(text string, tags []string, priority int, dueDate *time.Time) (*Todo, error) {
	todos, err := s.storage.LoadTodos()
	if err != nil {
		return nil, fmt.Errorf("failed to load todos: %w", err)
	}

	todo := NewTodo(text)
	todo.Tags = tags
	if priority > 0 && priority <= 5 {
		todo.Priority = priority
	}
	todo.DueAt = dueDate

	todos = append(todos, *todo)
	
	if err := s.storage.SaveTodos(todos); err != nil {
		return nil, fmt.Errorf("failed to save todos: %w", err)
	}

	return todo, nil
}

// List returns todos based on filters
func (s *Service) List(filters ListFilters) ([]Todo, error) {
	todos, err := s.storage.LoadTodos()
	if err != nil {
		return nil, fmt.Errorf("failed to load todos: %w", err)
	}

	var filtered []Todo
	for _, todo := range todos {
		if s.matchesFilters(todo, filters) {
			filtered = append(filtered, todo)
		}
	}

	return filtered, nil
}

// Update modifies an existing todo
func (s *Service) Update(id uint64, updates UpdateOptions) error {
	todos, err := s.storage.LoadTodos()
	if err != nil {
		return fmt.Errorf("failed to load todos: %w", err)
	}

	found := false
	for i := range todos {
		if todos[i].ID == id {
			found = true
			
			if updates.Text != nil {
				todos[i].Text = *updates.Text
			}
			if updates.Priority != nil {
				todos[i].Priority = *updates.Priority
			}
			if updates.DueAt != nil {
				if updates.ClearDue {
					todos[i].DueAt = nil
				} else {
					todos[i].DueAt = updates.DueAt
				}
			}
			if updates.AddTags != nil {
				todos[i].Tags = s.addTags(todos[i].Tags, updates.AddTags)
			}
			if updates.RemoveTags != nil {
				todos[i].Tags = s.removeTags(todos[i].Tags, updates.RemoveTags)
			}
			
			break
		}
	}

	if !found {
		return fmt.Errorf("todo with ID %d not found", id)
	}

	return s.storage.SaveTodos(todos)
}

// Complete marks a todo as done
func (s *Service) Complete(id uint64) error {
	todos, err := s.storage.LoadTodos()
	if err != nil {
		return fmt.Errorf("failed to load todos: %w", err)
	}

	found := false
	for i := range todos {
		if todos[i].ID == id {
			found = true
			todos[i].Complete()
			break
		}
	}

	if !found {
		return fmt.Errorf("todo with ID %d not found", id)
	}

	return s.storage.SaveTodos(todos)
}

// Uncomplete marks a todo as not done
func (s *Service) Uncomplete(id uint64) error {
	todos, err := s.storage.LoadTodos()
	if err != nil {
		return fmt.Errorf("failed to load todos: %w", err)
	}

	found := false
	for i := range todos {
		if todos[i].ID == id {
			found = true
			todos[i].Uncomplete()
			break
		}
	}

	if !found {
		return fmt.Errorf("todo with ID %d not found", id)
	}

	return s.storage.SaveTodos(todos)
}

// Delete removes a todo
func (s *Service) Delete(id uint64) error {
	todos, err := s.storage.LoadTodos()
	if err != nil {
		return fmt.Errorf("failed to load todos: %w", err)
	}

	var filtered []Todo
	found := false
	for _, todo := range todos {
		if todo.ID != id {
			filtered = append(filtered, todo)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("todo with ID %d not found", id)
	}

	return s.storage.SaveTodos(filtered)
}

// Clear removes todos based on filters
func (s *Service) Clear(done bool, before *time.Time) (int, error) {
	todos, err := s.storage.LoadTodos()
	if err != nil {
		return 0, fmt.Errorf("failed to load todos: %w", err)
	}

	var filtered []Todo
	count := 0
	for _, todo := range todos {
		shouldRemove := false
		
		if done && todo.Done {
			shouldRemove = true
		}
		
		if before != nil && todo.CreatedAt.Before(*before) {
			shouldRemove = true
		}
		
		if !shouldRemove {
			filtered = append(filtered, todo)
		} else {
			count++
		}
	}

	if err := s.storage.SaveTodos(filtered); err != nil {
		return 0, fmt.Errorf("failed to save todos: %w", err)
	}

	return count, nil
}

// GetByID returns a todo by ID
func (s *Service) GetByID(id uint64) (*Todo, error) {
	todos, err := s.storage.LoadTodos()
	if err != nil {
		return nil, fmt.Errorf("failed to load todos: %w", err)
	}

	for _, todo := range todos {
		if todo.ID == id {
			return &todo, nil
		}
	}

	return nil, fmt.Errorf("todo with ID %d not found", id)
}

// Helper functions
func (s *Service) matchesFilters(todo Todo, filters ListFilters) bool {
	// Filter by status
	if filters.Status != "" {
		switch filters.Status {
		case "done":
			if !todo.Done {
				return false
			}
		case "pending":
			if todo.Done {
				return false
			}
		}
	}

	// Filter by tags
	if len(filters.Tags) > 0 {
		hasTag := false
		for _, filterTag := range filters.Tags {
			for _, todoTag := range todo.Tags {
				if strings.EqualFold(todoTag, filterTag) {
					hasTag = true
					break
				}
			}
			if hasTag {
				break
			}
		}
		if !hasTag {
			return false
		}
	}

	// Filter by date range
	if filters.Before != nil && !todo.CreatedAt.Before(*filters.Before) {
		return false
	}
	if filters.After != nil && !todo.CreatedAt.After(*filters.After) {
		return false
	}

	// Filter by priority
	if filters.MinPriority > 0 && todo.Priority < filters.MinPriority {
		return false
	}

	return true
}

func (s *Service) addTags(existing, new []string) []string {
	tagMap := make(map[string]bool)
	for _, tag := range existing {
		tagMap[strings.ToLower(tag)] = true
	}
	
	result := append([]string{}, existing...)
	for _, tag := range new {
		if !tagMap[strings.ToLower(tag)] {
			result = append(result, tag)
			tagMap[strings.ToLower(tag)] = true
		}
	}
	
	return result
}

func (s *Service) removeTags(existing, remove []string) []string {
	removeMap := make(map[string]bool)
	for _, tag := range remove {
		removeMap[strings.ToLower(tag)] = true
	}
	
	var result []string
	for _, tag := range existing {
		if !removeMap[strings.ToLower(tag)] {
			result = append(result, tag)
		}
	}
	
	return result
}

// ListFilters defines filters for listing todos
type ListFilters struct {
	Status      string    // "all", "done", "pending"
	Tags        []string
	Before      *time.Time
	After       *time.Time
	MinPriority int
}

// UpdateOptions defines options for updating a todo
type UpdateOptions struct {
	Text       *string
	Priority   *int
	DueAt      *time.Time
	ClearDue   bool
	AddTags    []string
	RemoveTags []string
}
