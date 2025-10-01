# Todo List API

A RESTful API for managing todo lists with user authentication.

## Features

- User registration and authentication
- JWT-based authorization
- SQLite database with migrations
- RESTful API endpoints
- Clean architecture
- Configuration management
- Middleware for logging and authentication

## Project Structure

```
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── domain/          # Domain models and interfaces
│   ├── handler/         # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic layer
│   └── utils/           # Utility functions
├── migrations/          # Database migrations
├── config.yaml          # Configuration file
└── main.go              # Application entry point
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register a new user
- `POST /api/v1/auth/login` - Login user

### Todos
- `GET /api/v1/todos` - Get all todos for authenticated user
- `POST /api/v1/todos` - Create a new todo
- `GET /api/v1/todos/:id` - Get a specific todo
- `PUT /api/v1/todos/:id` - Update a todo
- `DELETE /api/v1/todos/:id` - Delete a todo

## Setup

1. Install dependencies:
```bash
go mod tidy
```

2. Run the application:
```bash
go run main.go
```

The API will be available at `http://localhost:8080`

## Configuration

Configuration is managed through `config.yaml` file and can be overridden with environment variables.