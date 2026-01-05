package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/application/usecases"
	"github.com/francisco/demo-todo/internal/domain/todo"
)

// TodoHandler handles HTTP requests for TODO operations
type TodoHandler struct {
	createUseCase   *usecases.CreateTodoUseCase
	getTodosUseCase *usecases.GetTodosUseCase
	updateUseCase   *usecases.UpdateTodoUseCase
	completeUseCase *usecases.CompleteTodoUseCase
}

// NewTodoHandler creates a new TodoHandler
func NewTodoHandler(
	createUseCase *usecases.CreateTodoUseCase,
	getTodosUseCase *usecases.GetTodosUseCase,
	updateUseCase *usecases.UpdateTodoUseCase,
	completeUseCase *usecases.CompleteTodoUseCase,
) *TodoHandler {
	return &TodoHandler{
		createUseCase:   createUseCase,
		getTodosUseCase: getTodosUseCase,
		updateUseCase:   updateUseCase,
		completeUseCase: completeUseCase,
	}
}

// CreateTodo handles POST /v1/todos
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req dto.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	response, err := h.createUseCase.Execute(req)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, response)
}

// GetTodos handles GET /v1/todos?user_id={user_id}
func (h *TodoHandler) GetTodos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		respondWithError(w, http.StatusBadRequest, "user_id query parameter is required")
		return
	}

	responses, err := h.getTodosUseCase.Execute(userID)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, responses)
}

// UpdateTodo handles PUT /v1/todos/{id}
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Extract ID from path
	todoID := extractIDFromPath(r.URL.Path, "/v1/todos/")
	if todoID == "" {
		respondWithError(w, http.StatusBadRequest, "todo_id is required in path")
		return
	}

	var req dto.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	response, err := h.updateUseCase.Execute(todoID, req)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

// CompleteTodo handles PATCH /v1/todos/{id}/complete
func (h *TodoHandler) CompleteTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		respondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Extract ID from path
	path := r.URL.Path
	path = strings.TrimSuffix(path, "/complete")
	todoID := extractIDFromPath(path, "/v1/todos/")
	if todoID == "" {
		respondWithError(w, http.StatusBadRequest, "todo_id is required in path")
		return
	}

	response, err := h.completeUseCase.Execute(todoID)
	if err != nil {
		handleUseCaseError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

// Helper functions

func extractIDFromPath(path, prefix string) string {
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	id := strings.TrimPrefix(path, prefix)
	id = strings.TrimSuffix(id, "/")
	return id
}

func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

func handleUseCaseError(w http.ResponseWriter, err error) {
	if errors.Is(err, todo.ErrTodoNotFound) {
		respondWithError(w, http.StatusNotFound, "todo not found")
		return
	}

	// Validation errors (from domain)
	if strings.Contains(err.Error(), "cannot be empty") ||
		strings.Contains(err.Error(), "cannot exceed") ||
		strings.Contains(err.Error(), "invalid") ||
		strings.Contains(err.Error(), "must be") {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Business rule violations
	if strings.Contains(err.Error(), "already completed") ||
		strings.Contains(err.Error(), "cannot change status") {
		respondWithError(w, http.StatusConflict, err.Error())
		return
	}

	// Internal server error
	respondWithError(w, http.StatusInternalServerError, "internal server error")
}
