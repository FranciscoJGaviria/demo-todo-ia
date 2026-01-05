package usecases

import (
	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/domain/todo"
)

// CompleteTodoUseCase handles marking a TODO as complete
type CompleteTodoUseCase struct {
	repo todo.Repository
}

// NewCompleteTodoUseCase creates a new CompleteTodoUseCase
func NewCompleteTodoUseCase(repo todo.Repository) *CompleteTodoUseCase {
	return &CompleteTodoUseCase{repo: repo}
}

// Execute marks a TODO as completed
func (uc *CompleteTodoUseCase) Execute(todoIDStr string) (*dto.TodoResponse, error) {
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

	// Mark as complete
	if err := todoEntity.Complete(); err != nil {
		return nil, err
	}

	// Persist changes
	if err := uc.repo.Update(todoEntity); err != nil {
		return nil, err
	}

	// Convert to response
	response := dto.ToTodoResponse(todoEntity)
	return &response, nil
}
