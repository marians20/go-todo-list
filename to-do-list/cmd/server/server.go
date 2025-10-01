package server

import (
	"fmt"
	"log"

	"todo-api/internal/config"
	"todo-api/internal/handler"
	"todo-api/internal/middleware"
	"todo-api/internal/repository"
	"todo-api/internal/service"
	"todo-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/file"
)

func Run() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize database
	db, err := utils.InitDB(cfg.Database.DSN)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Run migrations
	if err := runMigrations(cfg); err != nil {
		log.Printf("Migration warning: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	todoRepo := repository.NewTodoRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo, cfg.Auth.JWTSecret)
	todoService := service.NewTodoService(todoRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userService)
	todoHandler := handler.NewTodoHandler(todoService)

	// Setup router
	router := setupRouter(cfg, authHandler, todoHandler)

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting server on %s", addr)
	return router.Run(addr)
}

func setupRouter(cfg *config.Config, authHandler *handler.AuthHandler, todoHandler *handler.TodoHandler) *gin.Engine {
	gin.SetMode(cfg.Server.Mode)

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg.Auth.JWTSecret))
		{
			// Todo routes
			todos := protected.Group("/todos")
			{
				todos.GET("", todoHandler.GetTodos)
				todos.POST("", todoHandler.CreateTodo)
				todos.GET("/:id", todoHandler.GetTodo)
				todos.PUT("/:id", todoHandler.UpdateTodo)
				todos.DELETE("/:id", todoHandler.DeleteTodo)
			}
		}
	}

	return router
}

func runMigrations(cfg *config.Config) error {
	db, err := utils.InitDB(cfg.Database.DSN)
	if err != nil {
		return err
	}
	defer db.Close()

	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		return err
	}

	fileSource, err := (&file.File{}).Open(cfg.Database.MigrationsPath)
	if err != nil {
		return err
	}

	m, err := migrate.NewWithInstance("file", fileSource, "sqlite3", driver)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}

	return nil
}
