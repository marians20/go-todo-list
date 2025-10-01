package service

import (
	"context"
	"fmt"

	"todo-api/internal/domain"
)

type todoService struct {
	repo domain.TodoRepository
}

// NewTodoService creates a new todo service
func NewTodoService(repo domain.TodoRepository) domain.TodoService {
	return &todoService{repo: repo}
}

func (s *todoService) CreateTodo(ctx context.Context, userID int, req *domain.TodoRequest) (*domain.Todo, error) {
	todo := &domain.Todo{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Completed:   req.Completed,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
	}

	// Set default priority if not provided
	if todo.Priority == "" {
		todo.Priority = "medium"
	}

	if err := s.repo.Create(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}

	return todo, nil
}

func (s *todoService) GetTodo(ctx context.Context, id int, userID int) (*domain.Todo, error) {
	todo, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}

	return todo, nil
}

func (s *todoService) GetTodos(ctx context.Context, userID int) ([]*domain.Todo, error) {
	todos, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get todos: %w", err)
	}

	return todos, nil
}

func (s *todoService) UpdateTodo(ctx context.Context, id int, userID int, req *domain.TodoRequest) (*domain.Todo, error) {
	// Get existing todo
	todo, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}

	// Update fields
	todo.Title = req.Title
	todo.Description = req.Description
	todo.Completed = req.Completed
	todo.Priority = req.Priority
	todo.DueDate = req.DueDate

	// Set default priority if not provided
	if todo.Priority == "" {
		todo.Priority = "medium"
	}

	if err := s.repo.Update(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}

	return todo, nil
}

func (s *todoService) DeleteTodo(ctx context.Context, id int, userID int) error {
	if err := s.repo.Delete(ctx, id, userID); err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	return nil
}
