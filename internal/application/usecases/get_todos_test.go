package usecases

import (
	"errors"
	"testing"

	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

func TestGetTodosUseCase_Execute(t *testing.T) {
	repo := newMockTodoRepository()

	// Create some test todos
	userID, _ := user.NewUserID("user-123")
	title1, _ := todo.NewTitle("Buy groceries")
	desc1, _ := todo.NewDescription("Milk and eggs")
	todo1, _ := todo.NewTodo(userID, title1, desc1)
	repo.Save(todo1)

	title2, _ := todo.NewTitle("Clean house")
	desc2, _ := todo.NewDescription("Living room")
	todo2, _ := todo.NewTodo(userID, title2, desc2)
	repo.Save(todo2)

	// Create todo for different user
	userID2, _ := user.NewUserID("user-456")
	title3, _ := todo.NewTitle("Read book")
	desc3, _ := todo.NewDescription("Chapter 5")
	todo3, _ := todo.NewTodo(userID2, title3, desc3)
	repo.Save(todo3)

	useCase := NewGetTodosUseCase(repo)

	// Execute
	responses, err := useCase.Execute("user-123")
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if len(responses) != 2 {
		t.Errorf("Execute() returned %v todos, want 2", len(responses))
	}

	// Verify todos belong to correct user
	for _, resp := range responses {
		if resp.UserID != "user-123" {
			t.Errorf("Execute() returned todo for wrong user: %v", resp.UserID)
		}
	}
}

func TestGetTodosUseCase_Execute_NoTodos(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewGetTodosUseCase(repo)

	responses, err := useCase.Execute("user-999")
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if len(responses) != 0 {
		t.Errorf("Execute() returned %v todos, want 0", len(responses))
	}
}

func TestGetTodosUseCase_Execute_InvalidUserID(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewGetTodosUseCase(repo)

	_, err := useCase.Execute("")
	if err == nil {
		t.Errorf("Execute() expected error for invalid user_id")
	}
}

func TestGetTodosUseCase_Execute_RepositoryError(t *testing.T) {
	repo := newMockTodoRepository()
	repo.findErr = errors.New("database error")
	useCase := NewGetTodosUseCase(repo)

	_, err := useCase.Execute("user-123")
	if err == nil {
		t.Errorf("Execute() expected error from repository")
	}
}
