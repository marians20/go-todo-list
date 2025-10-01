# Development Guide

## Project Structure

This project follows Clean Architecture principles with clear separation of concerns:

```
├── cmd/
│   └── server/          # Application entry point and server setup
├── internal/
│   ├── config/          # Configuration management using Viper
│   ├── domain/          # Domain models and interfaces (entities)
│   ├── handler/         # HTTP handlers (controllers)
│   ├── middleware/      # HTTP middleware (auth, CORS, logging)
│   ├── repository/      # Data access layer (database operations)
│   ├── service/         # Business logic layer (use cases)
│   └── utils/           # Utility functions (auth helpers, db connection)
├── migrations/          # Database migrations
├── config.yaml          # Configuration file
└── main.go              # Application entry point
```

## Architecture Layers

### 1. Domain Layer (`internal/domain/`)
- **Purpose**: Contains business entities and interfaces
- **Files**:
  - `user.go`: User entity and request/response models
  - `todo.go`: Todo entity and request/response models  
  - `interfaces.go`: Repository and service interfaces
- **Dependencies**: None (pure business logic)

### 2. Repository Layer (`internal/repository/`)
- **Purpose**: Data access and persistence
- **Files**:
  - `user_repository.go`: User data operations
  - `todo_repository.go`: Todo data operations
- **Dependencies**: Domain interfaces, database
- **Responsibilities**:
  - CRUD operations
  - Database queries
  - Data mapping

### 3. Service Layer (`internal/service/`)
- **Purpose**: Business logic and use cases
- **Files**:
  - `user_service.go`: User-related business logic
  - `todo_service.go`: Todo-related business logic
- **Dependencies**: Domain interfaces, repository layer
- **Responsibilities**:
  - Authentication and authorization
  - Business rule validation
  - Data transformation

### 4. Handler Layer (`internal/handler/`)
- **Purpose**: HTTP request/response handling
- **Files**:
  - `auth_handler.go`: Authentication endpoints
  - `todo_handler.go`: Todo CRUD endpoints
- **Dependencies**: Service layer
- **Responsibilities**:
  - Request validation
  - Response formatting
  - HTTP status codes

### 5. Middleware Layer (`internal/middleware/`)
- **Purpose**: Cross-cutting concerns
- **Files**:
  - `auth.go`: JWT authentication middleware
  - `cors.go`: CORS middleware
- **Responsibilities**:
  - Authentication validation
  - Request/response modification
  - Security headers

## Key Design Decisions

### 1. Clean Architecture
- **Benefit**: Clear separation of concerns, testable, maintainable
- **Implementation**: Dependency inversion through interfaces

### 2. JWT Authentication  
- **Benefit**: Stateless, scalable authentication
- **Implementation**: HS256 signing, 24-hour expiry

### 3. SQLite with Migrations
- **Benefit**: Simple deployment, version-controlled schema
- **Implementation**: golang-migrate for schema versioning

### 4. Gin Framework
- **Benefit**: Fast, lightweight HTTP framework
- **Implementation**: RESTful API with middleware support

### 5. Viper Configuration
- **Benefit**: Flexible configuration with environment variable support
- **Implementation**: YAML config with env override

## Database Design

### Users Table
```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(50) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
```

### Todos Table
```sql
CREATE TABLE todos (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    priority VARCHAR(10) NOT NULL DEFAULT 'medium',
    due_date DATETIME,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

## Security Features

### 1. Password Hashing
- **Algorithm**: bcrypt with default cost (10)
- **Storage**: Hashed passwords never returned in API responses

### 2. JWT Security
- **Signing**: HMAC-SHA256 algorithm
- **Claims**: User ID, username, email, expiry
- **Validation**: Signature and expiry validation

### 3. Authorization
- **Implementation**: Bearer token in Authorization header
- **Scope**: User can only access their own todos

### 4. Input Validation
- **Framework**: Gin's built-in validation using struct tags
- **Coverage**: All request payloads validated

## Error Handling

### Strategy
- **Consistent**: All errors returned as JSON with error field
- **Informative**: Clear error messages for debugging
- **Secure**: No sensitive information in error responses

### HTTP Status Codes
- `200 OK`: Successful GET, PUT, DELETE
- `201 Created`: Successful POST
- `400 Bad Request`: Validation errors
- `401 Unauthorized`: Authentication required
- `404 Not Found`: Resource not found
- `500 Internal Server Error`: Server errors

## Testing Strategy

### Current Testing
- **Integration**: `test_api.sh` script tests all endpoints
- **Coverage**: Authentication, CRUD operations, error cases

### Recommended Additions
- **Unit Tests**: Service and repository layer tests
- **Test Database**: Separate SQLite file for tests
- **Mocking**: Mock interfaces for isolated testing

## Configuration

### Environment Variables
All config values can be overridden with environment variables using `TODO_` prefix:

```bash
export TODO_SERVER_PORT=3000
export TODO_AUTH_JWT_SECRET=your-production-secret
export TODO_DATABASE_DSN=./prod.db
```

### Production Configuration
```yaml
server:
  host: "0.0.0.0"
  port: 8080
  mode: "release"

database:
  dsn: "/app/data/todos.db"

auth:
  jwt_secret: "your-strong-production-secret"
  jwt_expiry: "24h"
```

## Deployment

### Build
```bash
go build -o todo-api .
```

### Run
```bash
./todo-api
```

### Docker (Future Enhancement)
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o todo-api .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/todo-api .
COPY --from=builder /app/config.yaml .
COPY --from=builder /app/migrations ./migrations/
CMD ["./todo-api"]
```

## Performance Considerations

### Database
- **Indexes**: User email, todo user_id, completed status
- **Connection Pooling**: Single connection for SQLite
- **Migrations**: Automatic on startup

### API
- **Middleware**: Gin's recovery and logging
- **JSON**: Fast JSON serialization with Gin
- **Auth**: Stateless JWT (no database lookups)

## Future Enhancements

### Features
1. **Todo Categories/Tags**: Group todos by category
2. **Todo Sharing**: Share todos with other users  
3. **Pagination**: Limit todos per page
4. **Search**: Full-text search in todos
5. **File Attachments**: Attach files to todos

### Technical
1. **Database**: PostgreSQL for production
2. **Caching**: Redis for session management
3. **Logging**: Structured logging with logrus
4. **Metrics**: Prometheus metrics
5. **API Versioning**: Support multiple API versions

### Security
1. **Rate Limiting**: Prevent API abuse
2. **HTTPS**: TLS/SSL support
3. **OAuth**: Third-party authentication
4. **Audit Logging**: Track user actions