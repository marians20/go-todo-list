package service

import (
	"context"
	"fmt"

	"todo-api/internal/domain"
	"todo-api/internal/utils"
)

type userService struct {
	repo      domain.UserRepository
	jwtSecret string
}

// NewUserService creates a new user service
func NewUserService(repo domain.UserRepository, jwtSecret string) domain.UserService {
	return &userService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *userService) Register(ctx context.Context, req *domain.UserRequest) (*domain.AuthResponse, error) {
	// Check if user already exists
	existingUser, _ := s.repo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &domain.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate token
	token, err := utils.GenerateToken(user, s.jwtSecret, 24*60*60*1000000000) // 24 hours
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Clear password from response
	user.Password = ""

	return &domain.AuthResponse{
		User:  *user,
		Token: token,
	}, nil
}

func (s *userService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthResponse, error) {
	// Get user by email
	user, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check password
	if !utils.CheckPassword(user.Password, req.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate token
	token, err := utils.GenerateToken(user, s.jwtSecret, 24*60*60*1000000000) // 24 hours
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Clear password from response
	user.Password = ""

	return &domain.AuthResponse{
		User:  *user,
		Token: token,
	}, nil
}

func (s *userService) GetUserFromToken(tokenString string) (*domain.User, error) {
	claims, err := utils.ValidateToken(tokenString, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	user, err := s.repo.GetByID(context.Background(), claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Clear password
	user.Password = ""

	return user, nil
}
