package todo

import (
	"time"
)

// Todo represents a todo item
type Todo struct {
	ID          uint64    `json:"id"`
	Text        string    `json:"text"`
	Done        bool      `json:"done"`
	Tags        []string  `json:"tags,omitempty"`
	Priority    int       `json:"priority,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	DueAt       *time.Time `json:"due_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// Todos represents a collection of todo items
type Todos []Todo

// NewTodo creates a new todo item
func NewTodo(text string) *Todo {
	return &Todo{
		ID:        generateID(),
		Text:      text,
		Done:      false,
		CreatedAt: time.Now(),
		Priority:  3, // Default priority
	}
}

// Complete marks a todo as done
func (t *Todo) Complete() {
	t.Done = true
	now := time.Now()
	t.CompletedAt = &now
}

// Uncomplete marks a todo as not done
func (t *Todo) Uncomplete() {
	t.Done = false
	t.CompletedAt = nil
}

// IsOverdue checks if the todo is overdue
func (t *Todo) IsOverdue() bool {
	if t.DueAt == nil || t.Done {
		return false
	}
	return time.Now().After(*t.DueAt)
}

var lastID uint64

func generateID() uint64 {
	lastID++
	return uint64(time.Now().Unix())*1000 + lastID
}
