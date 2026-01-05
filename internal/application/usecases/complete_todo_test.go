package usecases

import (
	"errors"
	"testing"

	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

func TestCompleteTodoUseCase_Execute(t *testing.T) {
	repo := newMockTodoRepository()

	// Create a test todo
	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewCompleteTodoUseCase(repo)

	response, err := useCase.Execute(todoEntity.ID().Value())
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if response.Status != "completed" {
		t.Errorf("Execute() Status = %v, want %v", response.Status, "completed")
	}

	// Verify in repository
	updated, _ := repo.FindByID(todoEntity.ID())
	if !updated.IsCompleted() {
		t.Errorf("Execute() todo not marked as completed in repository")
	}
}

func TestCompleteTodoUseCase_Execute_TodoNotFound(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCompleteTodoUseCase(repo)

	_, err := useCase.Execute("550e8400-e29b-41d4-a716-446655440000")
	if err == nil {
		t.Errorf("Execute() expected error for non-existent todo")
	}
}

func TestCompleteTodoUseCase_Execute_AlreadyCompleted(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	todoEntity.Complete()
	repo.Save(todoEntity)

	useCase := NewCompleteTodoUseCase(repo)

	_, err := useCase.Execute(todoEntity.ID().Value())
	if err == nil {
		t.Errorf("Execute() expected error for already completed todo")
	}
}

func TestCompleteTodoUseCase_Execute_InvalidTodoID(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCompleteTodoUseCase(repo)

	_, err := useCase.Execute("invalid-id")
	if err == nil {
		t.Errorf("Execute() expected error for invalid todo_id")
	}
}

func TestCompleteTodoUseCase_Execute_FindByIDError(t *testing.T) {
	repo := newMockTodoRepository()
	repo.findByIDErr = errors.New("database error")
	useCase := NewCompleteTodoUseCase(repo)

	_, err := useCase.Execute("550e8400-e29b-41d4-a716-446655440000")
	if err == nil {
		t.Errorf("Execute() expected error from repository")
	}
}

func TestCompleteTodoUseCase_Execute_UpdateError(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	repo.updateErr = errors.New("database error")
	useCase := NewCompleteTodoUseCase(repo)

	_, err := useCase.Execute(todoEntity.ID().Value())
	if err == nil {
		t.Errorf("Execute() expected error from repository")
	}
}
