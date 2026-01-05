package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/application/usecases"
	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
	"github.com/francisco/demo-todo/internal/infrastructure/repository/memory"
)

func setupHandler() *TodoHandler {
	repo := memory.NewTodoRepository()
	createUseCase := usecases.NewCreateTodoUseCase(repo)
	getTodosUseCase := usecases.NewGetTodosUseCase(repo)
	updateUseCase := usecases.NewUpdateTodoUseCase(repo)
	completeUseCase := usecases.NewCompleteTodoUseCase(repo)

	return NewTodoHandler(createUseCase, getTodosUseCase, updateUseCase, completeUseCase)
}

func TestTodoHandler_CreateTodo(t *testing.T) {
	handler := setupHandler()

	reqBody := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       "Buy groceries",
		Description: "Milk and eggs",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/v1/todos", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateTodo(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("CreateTodo() status = %v, want %v", w.Code, http.StatusCreated)
	}

	var response dto.TodoResponse
	json.NewDecoder(w.Body).Decode(&response)

	if response.ID == "" {
		t.Errorf("CreateTodo() response ID is empty")
	}

	if response.UserID != "user-123" {
		t.Errorf("CreateTodo() UserID = %v, want %v", response.UserID, "user-123")
	}
}

func TestTodoHandler_CreateTodo_InvalidRequest(t *testing.T) {
	handler := setupHandler()

	reqBody := dto.CreateTodoRequest{
		UserID:      "",
		Title:       "Buy groceries",
		Description: "Milk and eggs",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/v1/todos", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateTodo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateTodo() status = %v, want %v", w.Code, http.StatusBadRequest)
	}
}

func TestTodoHandler_CreateTodo_InvalidJSON(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodPost, "/v1/todos", strings.NewReader("invalid json"))
	w := httptest.NewRecorder()

	handler.CreateTodo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateTodo() status = %v, want %v", w.Code, http.StatusBadRequest)
	}
}

func TestTodoHandler_CreateTodo_MethodNotAllowed(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodGet, "/v1/todos", nil)
	w := httptest.NewRecorder()

	handler.CreateTodo(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("CreateTodo() status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestTodoHandler_GetTodos(t *testing.T) {
	handler := setupHandler()

	// Create some todos first
	repo := memory.NewTodoRepository()
	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	// Recreate handler with populated repo
	createUseCase := usecases.NewCreateTodoUseCase(repo)
	getTodosUseCase := usecases.NewGetTodosUseCase(repo)
	updateUseCase := usecases.NewUpdateTodoUseCase(repo)
	completeUseCase := usecases.NewCompleteTodoUseCase(repo)
	handler = NewTodoHandler(createUseCase, getTodosUseCase, updateUseCase, completeUseCase)

	req := httptest.NewRequest(http.MethodGet, "/v1/todos?user_id=user-123", nil)
	w := httptest.NewRecorder()

	handler.GetTodos(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetTodos() status = %v, want %v", w.Code, http.StatusOK)
	}

	var responses []dto.TodoResponse
	json.NewDecoder(w.Body).Decode(&responses)

	if len(responses) != 1 {
		t.Errorf("GetTodos() returned %v todos, want 1", len(responses))
	}
}

func TestTodoHandler_GetTodos_MissingUserID(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodGet, "/v1/todos", nil)
	w := httptest.NewRecorder()

	handler.GetTodos(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("GetTodos() status = %v, want %v", w.Code, http.StatusBadRequest)
	}
}

func TestTodoHandler_GetTodos_MethodNotAllowed(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodPost, "/v1/todos?user_id=user-123", nil)
	w := httptest.NewRecorder()

	handler.GetTodos(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GetTodos() status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestTodoHandler_UpdateTodo(t *testing.T) {
	repo := memory.NewTodoRepository()
	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	createUseCase := usecases.NewCreateTodoUseCase(repo)
	getTodosUseCase := usecases.NewGetTodosUseCase(repo)
	updateUseCase := usecases.NewUpdateTodoUseCase(repo)
	completeUseCase := usecases.NewCompleteTodoUseCase(repo)
	handler := NewTodoHandler(createUseCase, getTodosUseCase, updateUseCase, completeUseCase)

	newTitle := "Buy groceries and fruits"
	reqBody := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/v1/todos/"+todoEntity.ID().Value(), bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateTodo(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("UpdateTodo() status = %v, want %v", w.Code, http.StatusOK)
	}

	var response dto.TodoResponse
	json.NewDecoder(w.Body).Decode(&response)

	if response.Title != newTitle {
		t.Errorf("UpdateTodo() Title = %v, want %v", response.Title, newTitle)
	}
}

func TestTodoHandler_UpdateTodo_NotFound(t *testing.T) {
	handler := setupHandler()

	newTitle := "Buy groceries"
	reqBody := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/v1/todos/550e8400-e29b-41d4-a716-446655440000", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateTodo(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("UpdateTodo() status = %v, want %v", w.Code, http.StatusNotFound)
	}
}

func TestTodoHandler_UpdateTodo_InvalidJSON(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodPut, "/v1/todos/550e8400-e29b-41d4-a716-446655440000", strings.NewReader("invalid json"))
	w := httptest.NewRecorder()

	handler.UpdateTodo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateTodo() status = %v, want %v", w.Code, http.StatusBadRequest)
	}
}

func TestTodoHandler_UpdateTodo_MissingID(t *testing.T) {
	handler := setupHandler()

	newTitle := "Buy groceries"
	reqBody := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/v1/todos/", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateTodo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateTodo() status = %v, want %v", w.Code, http.StatusBadRequest)
	}
}

func TestTodoHandler_UpdateTodo_MethodNotAllowed(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodGet, "/v1/todos/550e8400-e29b-41d4-a716-446655440000", nil)
	w := httptest.NewRecorder()

	handler.UpdateTodo(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("UpdateTodo() status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestTodoHandler_CompleteTodo(t *testing.T) {
	repo := memory.NewTodoRepository()
	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	createUseCase := usecases.NewCreateTodoUseCase(repo)
	getTodosUseCase := usecases.NewGetTodosUseCase(repo)
	updateUseCase := usecases.NewUpdateTodoUseCase(repo)
	completeUseCase := usecases.NewCompleteTodoUseCase(repo)
	handler := NewTodoHandler(createUseCase, getTodosUseCase, updateUseCase, completeUseCase)

	req := httptest.NewRequest(http.MethodPatch, "/v1/todos/"+todoEntity.ID().Value()+"/complete", nil)
	w := httptest.NewRecorder()

	handler.CompleteTodo(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("CompleteTodo() status = %v, want %v", w.Code, http.StatusOK)
	}

	var response dto.TodoResponse
	json.NewDecoder(w.Body).Decode(&response)

	if response.Status != "completed" {
		t.Errorf("CompleteTodo() Status = %v, want %v", response.Status, "completed")
	}
}

func TestTodoHandler_CompleteTodo_NotFound(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodPatch, "/v1/todos/550e8400-e29b-41d4-a716-446655440000/complete", nil)
	w := httptest.NewRecorder()

	handler.CompleteTodo(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("CompleteTodo() status = %v, want %v", w.Code, http.StatusNotFound)
	}
}

func TestTodoHandler_CompleteTodo_AlreadyCompleted(t *testing.T) {
	repo := memory.NewTodoRepository()
	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	todoEntity.Complete()
	repo.Save(todoEntity)

	createUseCase := usecases.NewCreateTodoUseCase(repo)
	getTodosUseCase := usecases.NewGetTodosUseCase(repo)
	updateUseCase := usecases.NewUpdateTodoUseCase(repo)
	completeUseCase := usecases.NewCompleteTodoUseCase(repo)
	handler := NewTodoHandler(createUseCase, getTodosUseCase, updateUseCase, completeUseCase)

	req := httptest.NewRequest(http.MethodPatch, "/v1/todos/"+todoEntity.ID().Value()+"/complete", nil)
	w := httptest.NewRecorder()

	handler.CompleteTodo(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("CompleteTodo() status = %v, want %v", w.Code, http.StatusConflict)
	}
}

func TestTodoHandler_CompleteTodo_MissingID(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodPatch, "/v1/todos//complete", nil)
	w := httptest.NewRecorder()

	handler.CompleteTodo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CompleteTodo() status = %v, want %v", w.Code, http.StatusBadRequest)
	}
}

func TestTodoHandler_CompleteTodo_MethodNotAllowed(t *testing.T) {
	handler := setupHandler()

	req := httptest.NewRequest(http.MethodGet, "/v1/todos/550e8400-e29b-41d4-a716-446655440000/complete", nil)
	w := httptest.NewRecorder()

	handler.CompleteTodo(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("CompleteTodo() status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
	}
}
