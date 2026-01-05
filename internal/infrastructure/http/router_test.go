package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/application/usecases"
	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
	"github.com/francisco/demo-todo/internal/infrastructure/http/handlers"
	"github.com/francisco/demo-todo/internal/infrastructure/repository/memory"
)

func setupRouter() *Router {
	repo := memory.NewTodoRepository()
	createUseCase := usecases.NewCreateTodoUseCase(repo)
	getTodosUseCase := usecases.NewGetTodosUseCase(repo)
	updateUseCase := usecases.NewUpdateTodoUseCase(repo)
	completeUseCase := usecases.NewCompleteTodoUseCase(repo)

	todoHandler := handlers.NewTodoHandler(createUseCase, getTodosUseCase, updateUseCase, completeUseCase)
	router := NewRouter(todoHandler)
	router.RegisterRoutes()

	return router
}

func TestRouter_HealthCheck(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HealthCheck status = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRouter_NotFound(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/invalid-path", nil)
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("NotFound status = %v, want %v", w.Code, http.StatusNotFound)
	}
}

func TestRouter_MethodNotAllowed(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodDelete, "/v1/todos", nil)
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("MethodNotAllowed status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestRouter_CreateTodo(t *testing.T) {
	router := setupRouter()

	reqBody := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       "Buy groceries",
		Description: "Milk and eggs",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/v1/todos", bytes.NewReader(body))
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("CreateTodo status = %v, want %v", w.Code, http.StatusCreated)
	}
}

func TestRouter_GetTodos(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/v1/todos?user_id=user-123", nil)
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetTodos status = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRouter_UpdateTodo(t *testing.T) {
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
	todoHandler := handlers.NewTodoHandler(createUseCase, getTodosUseCase, updateUseCase, completeUseCase)
	router := NewRouter(todoHandler)
	router.RegisterRoutes()

	newTitle := "Buy groceries and fruits"
	reqBody := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/v1/todos/"+todoEntity.ID().Value(), bytes.NewReader(body))
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("UpdateTodo status = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRouter_CompleteTodo(t *testing.T) {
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
	todoHandler := handlers.NewTodoHandler(createUseCase, getTodosUseCase, updateUseCase, completeUseCase)
	router := NewRouter(todoHandler)
	router.RegisterRoutes()

	req := httptest.NewRequest(http.MethodPatch, "/v1/todos/"+todoEntity.ID().Value()+"/complete", nil)
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("CompleteTodo status = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRouter_InvalidTodoPath(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/v1/todos/invalid", nil)
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("InvalidTodoPath status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
	}
}

func TestRouter_CompleteTodoMethodNotAllowed(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/v1/todos/550e8400-e29b-41d4-a716-446655440000/complete", nil)
	w := httptest.NewRecorder()

	router.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("CompleteTodoMethodNotAllowed status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
	}
}
