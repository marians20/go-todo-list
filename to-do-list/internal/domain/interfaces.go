package domain

import "context"

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id int) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int) error
}

// TodoRepository defines the interface for todo data operations
type TodoRepository interface {
	Create(ctx context.Context, todo *Todo) error
	GetByID(ctx context.Context, id int, userID int) (*Todo, error)
	GetByUserID(ctx context.Context, userID int) ([]*Todo, error)
	Update(ctx context.Context, todo *Todo) error
	Delete(ctx context.Context, id int, userID int) error
}

// UserService defines the interface for user business logic
type UserService interface {
	Register(ctx context.Context, req *UserRequest) (*AuthResponse, error)
	Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
	GetUserFromToken(tokenString string) (*User, error)
}

// TodoService defines the interface for todo business logic
type TodoService interface {
	CreateTodo(ctx context.Context, userID int, req *TodoRequest) (*Todo, error)
	GetTodo(ctx context.Context, id int, userID int) (*Todo, error)
	GetTodos(ctx context.Context, userID int) ([]*Todo, error)
	UpdateTodo(ctx context.Context, id int, userID int, req *TodoRequest) (*Todo, error)
	DeleteTodo(ctx context.Context, id int, userID int) error
}
