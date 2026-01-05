package http

import (
	"net/http"
	"strings"

	"github.com/francisco/demo-todo/internal/infrastructure/http/handlers"
)

// Router sets up HTTP routes
type Router struct {
	mux         *http.ServeMux
	todoHandler *handlers.TodoHandler
}

// NewRouter creates a new Router
func NewRouter(todoHandler *handlers.TodoHandler) *Router {
	return &Router{
		mux:         http.NewServeMux(),
		todoHandler: todoHandler,
	}
}

// RegisterRoutes registers all application routes
func (r *Router) RegisterRoutes() {
	// Register TODO routes
	r.mux.HandleFunc("/v1/todos", r.handleTodos)
	r.mux.HandleFunc("/v1/todos/", r.handleTodosByID)

	// Health check endpoint
	r.mux.HandleFunc("/health", r.healthCheck)
}

// handleTodos routes requests to /v1/todos
func (r *Router) handleTodos(w http.ResponseWriter, req *http.Request) {
	// Exact match for /v1/todos
	if req.URL.Path != "/v1/todos" {
		http.NotFound(w, req)
		return
	}

	switch req.Method {
	case http.MethodPost:
		r.todoHandler.CreateTodo(w, req)
	case http.MethodGet:
		r.todoHandler.GetTodos(w, req)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleTodosByID routes requests to /v1/todos/{id} and /v1/todos/{id}/complete
func (r *Router) handleTodosByID(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	// Handle /v1/todos/{id}/complete
	if strings.HasSuffix(path, "/complete") {
		if req.Method == http.MethodPatch {
			r.todoHandler.CompleteTodo(w, req)
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Handle /v1/todos/{id}
	if req.Method == http.MethodPut {
		r.todoHandler.UpdateTodo(w, req)
		return
	}

	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

// healthCheck handles health check requests
func (r *Router) healthCheck(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}

// Handler returns the HTTP handler
func (r *Router) Handler() http.Handler {
	return r.mux
}
