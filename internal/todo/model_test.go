package todo

import (
	"testing"
	"time"
)

func TestNewTodo(t *testing.T) {
	text := "Test todo"
	todo := NewTodo(text)

	if todo == nil {
		t.Fatal("NewTodo returned nil")
	}

	if todo.Text != text {
		t.Errorf("Expected text %s, got %s", text, todo.Text)
	}

	if todo.Done {
		t.Error("New todo should not be done")
	}

	if todo.Priority != 3 {
		t.Errorf("Expected default priority 3, got %d", todo.Priority)
	}

	if todo.ID == 0 {
		t.Error("Todo ID should not be 0")
	}

	if todo.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

func TestTodoComplete(t *testing.T) {
	todo := NewTodo("Test todo")
	
	if todo.Done {
		t.Error("Todo should not be done initially")
	}
	
	if todo.CompletedAt != nil {
		t.Error("CompletedAt should be nil initially")
	}

	todo.Complete()

	if !todo.Done {
		t.Error("Todo should be done after Complete()")
	}

	if todo.CompletedAt == nil {
		t.Error("CompletedAt should not be nil after Complete()")
	}
}

func TestTodoUncomplete(t *testing.T) {
	todo := NewTodo("Test todo")
	todo.Complete()
	
	if !todo.Done {
		t.Error("Todo should be done after Complete()")
	}

	todo.Uncomplete()

	if todo.Done {
		t.Error("Todo should not be done after Uncomplete()")
	}

	if todo.CompletedAt != nil {
		t.Error("CompletedAt should be nil after Uncomplete()")
	}
}

func TestTodoIsOverdue(t *testing.T) {
	todo := NewTodo("Test todo")
	
	// No due date, should not be overdue
	if todo.IsOverdue() {
		t.Error("Todo without due date should not be overdue")
	}

	// Set future due date
	future := time.Now().Add(24 * time.Hour)
	todo.DueAt = &future
	if todo.IsOverdue() {
		t.Error("Todo with future due date should not be overdue")
	}

	// Set past due date
	past := time.Now().Add(-24 * time.Hour)
	todo.DueAt = &past
	if !todo.IsOverdue() {
		t.Error("Todo with past due date should be overdue")
	}

	// Complete the todo
	todo.Complete()
	if todo.IsOverdue() {
		t.Error("Completed todo should not be overdue")
	}
}
