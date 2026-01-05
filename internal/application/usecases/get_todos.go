package usecases

import (
	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

// GetTodosUseCase handles retrieving TODOs for a user
type GetTodosUseCase struct {
	repo todo.Repository
}

// NewGetTodosUseCase creates a new GetTodosUseCase
func NewGetTodosUseCase(repo todo.Repository) *GetTodosUseCase {
	return &GetTodosUseCase{repo: repo}
}

// Execute retrieves all TODOs for a specific user
func (uc *GetTodosUseCase) Execute(userIDStr string) ([]dto.TodoResponse, error) {
	// Validate and create UserID
	userID, err := user.NewUserID(userIDStr)
	if err != nil {
		return nil, err
	}

	// Retrieve TODOs from repository
	todos, err := uc.repo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	// Convert to response DTOs
	responses := dto.ToTodoResponseList(todos)
	return responses, nil
}
