package usecases

import (
	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

// CreateTodoUseCase handles the creation of a new TODO
type CreateTodoUseCase struct {
	repo todo.Repository
}

// NewCreateTodoUseCase creates a new CreateTodoUseCase
func NewCreateTodoUseCase(repo todo.Repository) *CreateTodoUseCase {
	return &CreateTodoUseCase{repo: repo}
}

// Execute creates a new TODO
func (uc *CreateTodoUseCase) Execute(req dto.CreateTodoRequest) (*dto.TodoResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Create value objects
	userID, err := user.NewUserID(req.UserID)
	if err != nil {
		return nil, err
	}

	title, err := todo.NewTitle(req.Title)
	if err != nil {
		return nil, err
	}

	description, err := todo.NewDescription(req.Description)
	if err != nil {
		return nil, err
	}

	// Create domain entity
	todoEntity, err := todo.NewTodo(userID, title, description)
	if err != nil {
		return nil, err
	}

	// Persist
	if err := uc.repo.Save(todoEntity); err != nil {
		return nil, err
	}

	// Convert to response
	response := dto.ToTodoResponse(todoEntity)
	return &response, nil
}
