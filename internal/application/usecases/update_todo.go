package usecases

import (
	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/domain/todo"
)

// UpdateTodoUseCase handles updating a TODO
type UpdateTodoUseCase struct {
	repo todo.Repository
}

// NewUpdateTodoUseCase creates a new UpdateTodoUseCase
func NewUpdateTodoUseCase(repo todo.Repository) *UpdateTodoUseCase {
	return &UpdateTodoUseCase{repo: repo}
}

// Execute updates an existing TODO
func (uc *UpdateTodoUseCase) Execute(todoIDStr string, req dto.UpdateTodoRequest) (*dto.TodoResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Parse TodoID
	todoID, err := todo.TodoIDFromString(todoIDStr)
	if err != nil {
		return nil, err
	}

	// Retrieve existing TODO
	todoEntity, err := uc.repo.FindByID(todoID)
	if err != nil {
		return nil, err
	}

	// Apply updates
	if req.Title != nil {
		title, err := todo.NewTitle(*req.Title)
		if err != nil {
			return nil, err
		}
		if err := todoEntity.UpdateTitle(title); err != nil {
			return nil, err
		}
	}

	if req.Description != nil {
		description, err := todo.NewDescription(*req.Description)
		if err != nil {
			return nil, err
		}
		if err := todoEntity.UpdateDescription(description); err != nil {
			return nil, err
		}
	}

	if req.Status != nil {
		status, err := todo.StatusFromString(*req.Status)
		if err != nil {
			return nil, err
		}
		if err := todoEntity.UpdateStatus(status); err != nil {
			return nil, err
		}
	}

	// Persist changes
	if err := uc.repo.Update(todoEntity); err != nil {
		return nil, err
	}

	// Convert to response
	response := dto.ToTodoResponse(todoEntity)
	return &response, nil
}
