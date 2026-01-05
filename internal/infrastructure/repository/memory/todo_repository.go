package memory

import (
	"sync"

	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

// TodoRepository is an in-memory implementation of todo.Repository
type TodoRepository struct {
	mu    sync.RWMutex
	todos map[string]*todo.Todo
}

// NewTodoRepository creates a new in-memory TodoRepository
func NewTodoRepository() *TodoRepository {
	return &TodoRepository{
		todos: make(map[string]*todo.Todo),
	}
}

// Save persists a new TODO
func (r *TodoRepository) Save(t *todo.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[t.ID().Value()]; exists {
		return todo.ErrTodoAlreadyExists
	}

	r.todos[t.ID().Value()] = t
	return nil
}

// FindByID retrieves a TODO by its ID
func (r *TodoRepository) FindByID(id todo.TodoID) (*todo.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.todos[id.Value()]
	if !ok {
		return nil, todo.ErrTodoNotFound
	}

	return t, nil
}

// FindByUserID retrieves all TODOs for a specific user
func (r *TodoRepository) FindByUserID(userID user.UserID) ([]*todo.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*todo.Todo
	for _, t := range r.todos {
		if t.UserID().Equals(userID) {
			result = append(result, t)
		}
	}

	return result, nil
}

// Update updates an existing TODO
func (r *TodoRepository) Update(t *todo.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[t.ID().Value()]; !exists {
		return todo.ErrTodoNotFound
	}

	r.todos[t.ID().Value()] = t
	return nil
}

// Delete removes a TODO by its ID
func (r *TodoRepository) Delete(id todo.TodoID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[id.Value()]; !exists {
		return todo.ErrTodoNotFound
	}

	delete(r.todos, id.Value())
	return nil
}
