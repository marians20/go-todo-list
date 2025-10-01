package domain

import "time"

// Todo represents a todo item
type Todo struct {
	ID          int        `json:"id" db:"id"`
	UserID      int        `json:"user_id" db:"user_id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	Completed   bool       `json:"completed" db:"completed"`
	Priority    string     `json:"priority" db:"priority"` // low, medium, high
	DueDate     *time.Time `json:"due_date,omitempty" db:"due_date"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// TodoRequest represents the request for creating/updating a todo
type TodoRequest struct {
	Title       string     `json:"title" binding:"required,min=1,max=200"`
	Description string     `json:"description" binding:"max=1000"`
	Completed   bool       `json:"completed"`
	Priority    string     `json:"priority" binding:"oneof=low medium high"`
	DueDate     *time.Time `json:"due_date,omitempty"`
}

// TodoResponse represents the response for todo operations
type TodoResponse struct {
	Todo    *Todo  `json:"todo,omitempty"`
	Message string `json:"message,omitempty"`
}
