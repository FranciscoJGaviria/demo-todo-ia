package dto

import (
	"time"

	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

// CreateTodoRequest represents the request to create a TODO
type CreateTodoRequest struct {
	UserID      string `json:"user_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// UpdateTodoRequest represents the request to update a TODO
type UpdateTodoRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// TodoResponse represents the response for a TODO
type TodoResponse struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ToTodoResponse converts a domain TODO to a DTO response
func ToTodoResponse(t *todo.Todo) TodoResponse {
	return TodoResponse{
		ID:          t.ID().Value(),
		UserID:      t.UserID().Value(),
		Title:       t.Title().Value(),
		Description: t.Description().Value(),
		Status:      t.Status().String(),
		CreatedAt:   t.CreatedAt(),
		UpdatedAt:   t.UpdatedAt(),
	}
}

// ToTodoResponseList converts a list of domain TODOs to DTO responses
func ToTodoResponseList(todos []*todo.Todo) []TodoResponse {
	responses := make([]TodoResponse, len(todos))
	for i, t := range todos {
		responses[i] = ToTodoResponse(t)
	}
	return responses
}

// Validate validates the CreateTodoRequest
func (r *CreateTodoRequest) Validate() error {
	if _, err := user.NewUserID(r.UserID); err != nil {
		return err
	}
	if _, err := todo.NewTitle(r.Title); err != nil {
		return err
	}
	if _, err := todo.NewDescription(r.Description); err != nil {
		return err
	}
	return nil
}

// Validate validates the UpdateTodoRequest
func (r *UpdateTodoRequest) Validate() error {
	if r.Title != nil {
		if _, err := todo.NewTitle(*r.Title); err != nil {
			return err
		}
	}
	if r.Description != nil {
		if _, err := todo.NewDescription(*r.Description); err != nil {
			return err
		}
	}
	if r.Status != nil {
		if _, err := todo.StatusFromString(*r.Status); err != nil {
			return err
		}
	}
	return nil
}
