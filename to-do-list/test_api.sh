#!/bin/bash

# API Testing Script for Todo List API

BASE_URL="http://localhost:8080/api/v1"

echo "=== Todo API Testing Script ==="
echo "Testing endpoints at $BASE_URL"
echo

# Test 1: Register a new user
echo "1. Registering a new user..."
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }')

echo "Register Response: $REGISTER_RESPONSE"
echo

# Extract token from response
TOKEN=$(echo $REGISTER_RESPONSE | grep -o '"token":"[^"]*' | cut -d'"' -f4)
echo "Extracted Token: $TOKEN"
echo

# Test 2: Login
echo "2. Testing login..."
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com", 
    "password": "password123"
  }')
  
echo "Login Response: $LOGIN_RESPONSE"
echo

# Test 3: Create a todo
echo "3. Creating a todo..."
TODO_RESPONSE=$(curl -s -X POST "$BASE_URL/todos" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "Test Todo",
    "description": "This is a test todo item",
    "priority": "high"
  }')

echo "Create Todo Response: $TODO_RESPONSE"
echo

# Test 4: Get all todos
echo "4. Getting all todos..."
TODOS_RESPONSE=$(curl -s -X GET "$BASE_URL/todos" \
  -H "Authorization: Bearer $TOKEN")

echo "Get Todos Response: $TODOS_RESPONSE"
echo

# Test 5: Create another todo with due date
echo "5. Creating another todo with due date..."
TODO2_RESPONSE=$(curl -s -X POST "$BASE_URL/todos" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "Complete Project",
    "description": "Finish the todo API project",
    "priority": "medium",
    "due_date": "2025-12-31T23:59:59Z"
  }')

echo "Create Todo 2 Response: $TODO2_RESPONSE"
echo

# Test 6: Update todo (mark as completed)
echo "6. Updating todo (marking as completed)..."
UPDATE_RESPONSE=$(curl -s -X PUT "$BASE_URL/todos/1" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "Test Todo - Updated",
    "description": "This is an updated test todo item",
    "completed": true,
    "priority": "high"
  }')

echo "Update Todo Response: $UPDATE_RESPONSE"
echo

# Test 7: Get specific todo
echo "7. Getting specific todo..."
SPECIFIC_TODO_RESPONSE=$(curl -s -X GET "$BASE_URL/todos/1" \
  -H "Authorization: Bearer $TOKEN")

echo "Get Specific Todo Response: $SPECIFIC_TODO_RESPONSE"
echo

# Test 8: Get all todos again to see changes
echo "8. Getting all todos again..."
FINAL_TODOS_RESPONSE=$(curl -s -X GET "$BASE_URL/todos" \
  -H "Authorization: Bearer $TOKEN")

echo "Final Todos Response: $FINAL_TODOS_RESPONSE"
echo

echo "=== Testing Complete ==="