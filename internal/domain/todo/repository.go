package todo

import (
	"errors"

	"github.com/francisco/demo-todo/internal/domain/user"
)

var (
	// ErrTodoNotFound is returned when a TODO is not found
	ErrTodoNotFound = errors.New("todo not found")
	// ErrTodoAlreadyExists is returned when a TODO already exists
	ErrTodoAlreadyExists = errors.New("todo already exists")
)

// Repository defines the interface for TODO persistence
type Repository interface {
	// Save persists a new TODO
	Save(todo *Todo) error

	// FindByID retrieves a TODO by its ID
	FindByID(id TodoID) (*Todo, error)

	// FindByUserID retrieves all TODOs for a specific user
	FindByUserID(userID user.UserID) ([]*Todo, error)

	// Update updates an existing TODO
	Update(todo *Todo) error

	// Delete removes a TODO by its ID
	Delete(id TodoID) error
}
