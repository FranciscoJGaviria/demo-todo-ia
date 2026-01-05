package todo

import (
	"errors"
	"time"

	"github.com/francisco/demo-todo/internal/domain/user"
)

// Todo represents the TODO aggregate root
type Todo struct {
	id          TodoID
	userID      user.UserID
	title       Title
	description Description
	status      Status
	createdAt   time.Time
	updatedAt   time.Time
}

// NewTodo creates a new Todo aggregate
func NewTodo(userID user.UserID, title Title, description Description) (*Todo, error) {
	if userID.Value() == "" {
		return nil, errors.New("user_id is required")
	}

	now := time.Now()
	return &Todo{
		id:          NewTodoID(),
		userID:      userID,
		title:       title,
		description: description,
		status:      StatusPending,
		createdAt:   now,
		updatedAt:   now,
	}, nil
}

// ReconstructTodo reconstructs a Todo from persistence (used by repository)
func ReconstructTodo(id TodoID, userID user.UserID, title Title, description Description, status Status, createdAt, updatedAt time.Time) *Todo {
	return &Todo{
		id:          id,
		userID:      userID,
		title:       title,
		description: description,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

// ID returns the Todo ID
func (t *Todo) ID() TodoID {
	return t.id
}

// UserID returns the User ID
func (t *Todo) UserID() user.UserID {
	return t.userID
}

// Title returns the title
func (t *Todo) Title() Title {
	return t.title
}

// Description returns the description
func (t *Todo) Description() Description {
	return t.description
}

// Status returns the status
func (t *Todo) Status() Status {
	return t.status
}

// CreatedAt returns the creation timestamp
func (t *Todo) CreatedAt() time.Time {
	return t.createdAt
}

// UpdatedAt returns the last update timestamp
func (t *Todo) UpdatedAt() time.Time {
	return t.updatedAt
}

// UpdateTitle updates the title of the TODO
func (t *Todo) UpdateTitle(title Title) error {
	t.title = title
	t.updatedAt = time.Now()
	return nil
}

// UpdateDescription updates the description of the TODO
func (t *Todo) UpdateDescription(description Description) error {
	t.description = description
	t.updatedAt = time.Now()
	return nil
}

// UpdateStatus updates the status of the TODO
func (t *Todo) UpdateStatus(status Status) error {
	// Business rule: cannot change status from completed to anything else
	if t.status == StatusCompleted && status != StatusCompleted {
		return errors.New("cannot change status of a completed TODO")
	}
	t.status = status
	t.updatedAt = time.Now()
	return nil
}

// Complete marks the TODO as completed
func (t *Todo) Complete() error {
	if t.status == StatusCompleted {
		return errors.New("TODO is already completed")
	}
	t.status = StatusCompleted
	t.updatedAt = time.Now()
	return nil
}

// IsCompleted checks if the TODO is completed
func (t *Todo) IsCompleted() bool {
	return t.status == StatusCompleted
}
