# Todo List API - API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
All protected endpoints require a Bearer token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

## Endpoints

### Authentication

#### POST /auth/register
Register a new user account.

**Request Body:**
```json
{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "password123"
}
```

**Response (201 Created):**
```json
{
  "user": {
    "id": 1,
    "username": "johndoe",
    "email": "john@example.com",
    "created_at": "2025-10-01T07:34:13.436578+03:00",
    "updated_at": "2025-10-01T07:34:13.436578+03:00"
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### POST /auth/login
Login with existing credentials.

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

**Response (200 OK):**
```json
{
  "user": {
    "id": 1,
    "username": "johndoe",
    "email": "john@example.com",
    "created_at": "2025-10-01T07:34:13.436578+03:00",
    "updated_at": "2025-10-01T07:34:13.436578+03:00"
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Todos (Protected Endpoints)

#### GET /todos
Get all todos for the authenticated user.

**Headers:**
```
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "todos": [
    {
      "id": 1,
      "user_id": 1,
      "title": "Complete project",
      "description": "Finish the todo API implementation",
      "completed": false,
      "priority": "high",
      "due_date": "2025-12-31T23:59:59Z",
      "created_at": "2025-10-01T07:34:13.50471+03:00",
      "updated_at": "2025-10-01T07:34:13.50471+03:00"
    }
  ]
}
```

#### POST /todos
Create a new todo item.

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "title": "Complete project",
  "description": "Finish the todo API implementation",
  "priority": "high",
  "due_date": "2025-12-31T23:59:59Z"
}
```

**Response (201 Created):**
```json
{
  "todo": {
    "id": 1,
    "user_id": 1,
    "title": "Complete project",
    "description": "Finish the todo API implementation",
    "completed": false,
    "priority": "high",
    "due_date": "2025-12-31T23:59:59Z",
    "created_at": "2025-10-01T07:34:13.50471+03:00",
    "updated_at": "2025-10-01T07:34:13.50471+03:00"
  }
}
```

#### GET /todos/:id
Get a specific todo by ID.

**Headers:**
```
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "todo": {
    "id": 1,
    "user_id": 1,
    "title": "Complete project",
    "description": "Finish the todo API implementation",  
    "completed": false,
    "priority": "high",
    "due_date": "2025-12-31T23:59:59Z",
    "created_at": "2025-10-01T07:34:13.50471+03:00",
    "updated_at": "2025-10-01T07:34:13.50471+03:00"
  }
}
```

#### PUT /todos/:id
Update an existing todo.

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "title": "Complete project - Updated",
  "description": "Finish the todo API implementation with tests",
  "completed": true,
  "priority": "high",
  "due_date": "2025-12-31T23:59:59Z"
}
```

**Response (200 OK):**
```json
{
  "todo": {
    "id": 1,
    "user_id": 1,
    "title": "Complete project - Updated",
    "description": "Finish the todo API implementation with tests",
    "completed": true,
    "priority": "high", 
    "due_date": "2025-12-31T23:59:59Z",
    "created_at": "2025-10-01T07:34:13.50471+03:00",
    "updated_at": "2025-10-01T07:34:13.523931+03:00"
  }
}
```

#### DELETE /todos/:id
Delete a todo item.

**Headers:**
```
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "Todo deleted successfully"
}
```

## Field Descriptions

### User Fields
- `id`: Unique user identifier
- `username`: User's display name (3-50 characters)
- `email`: User's email address (must be valid email format)
- `password`: User's password (minimum 6 characters, never returned in responses)
- `created_at`: Timestamp when user was created
- `updated_at`: Timestamp when user was last updated

### Todo Fields
- `id`: Unique todo identifier
- `user_id`: ID of the user who owns this todo
- `title`: Todo title (1-200 characters, required)
- `description`: Todo description (up to 1000 characters, optional)
- `completed`: Boolean indicating if todo is completed
- `priority`: Priority level ("low", "medium", "high")
- `due_date`: Optional due date in ISO 8601 format
- `created_at`: Timestamp when todo was created
- `updated_at`: Timestamp when todo was last updated

## Error Responses

### 400 Bad Request
```json
{
  "error": "Validation error message"
}
```

### 401 Unauthorized
```json
{
  "error": "Authorization header required"
}
```

### 404 Not Found
```json
{
  "error": "Todo not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "Internal server error message"
}
```