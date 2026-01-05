package memory

import (
	"testing"

	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

func TestTodoRepository_Save(t *testing.T) {
	repo := NewTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)

	err := repo.Save(todoEntity)
	if err != nil {
		t.Fatalf("Save() unexpected error: %v", err)
	}

	// Verify saved
	found, err := repo.FindByID(todoEntity.ID())
	if err != nil {
		t.Fatalf("FindByID() unexpected error: %v", err)
	}

	if !found.ID().Equals(todoEntity.ID()) {
		t.Errorf("FindByID() returned wrong todo")
	}
}

func TestTodoRepository_Save_AlreadyExists(t *testing.T) {
	repo := NewTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)

	repo.Save(todoEntity)

	err := repo.Save(todoEntity)
	if err != todo.ErrTodoAlreadyExists {
		t.Errorf("Save() expected ErrTodoAlreadyExists, got %v", err)
	}
}

func TestTodoRepository_FindByID(t *testing.T) {
	repo := NewTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	found, err := repo.FindByID(todoEntity.ID())
	if err != nil {
		t.Fatalf("FindByID() unexpected error: %v", err)
	}

	if !found.ID().Equals(todoEntity.ID()) {
		t.Errorf("FindByID() returned wrong todo")
	}
}

func TestTodoRepository_FindByID_NotFound(t *testing.T) {
	repo := NewTodoRepository()

	id := todo.NewTodoID()
	_, err := repo.FindByID(id)
	if err != todo.ErrTodoNotFound {
		t.Errorf("FindByID() expected ErrTodoNotFound, got %v", err)
	}
}

func TestTodoRepository_FindByUserID(t *testing.T) {
	repo := NewTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title1, _ := todo.NewTitle("Buy groceries")
	desc1, _ := todo.NewDescription("Milk and eggs")
	todo1, _ := todo.NewTodo(userID, title1, desc1)
	repo.Save(todo1)

	title2, _ := todo.NewTitle("Clean house")
	desc2, _ := todo.NewDescription("Living room")
	todo2, _ := todo.NewTodo(userID, title2, desc2)
	repo.Save(todo2)

	// Different user
	userID2, _ := user.NewUserID("user-456")
	title3, _ := todo.NewTitle("Read book")
	desc3, _ := todo.NewDescription("Chapter 5")
	todo3, _ := todo.NewTodo(userID2, title3, desc3)
	repo.Save(todo3)

	todos, err := repo.FindByUserID(userID)
	if err != nil {
		t.Fatalf("FindByUserID() unexpected error: %v", err)
	}

	if len(todos) != 2 {
		t.Errorf("FindByUserID() returned %v todos, want 2", len(todos))
	}
}

func TestTodoRepository_Update(t *testing.T) {
	repo := NewTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	newTitle, _ := todo.NewTitle("Buy groceries and fruits")
	todoEntity.UpdateTitle(newTitle)

	err := repo.Update(todoEntity)
	if err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}

	// Verify updated
	found, _ := repo.FindByID(todoEntity.ID())
	if found.Title().Value() != newTitle.Value() {
		t.Errorf("Update() title not updated")
	}
}

func TestTodoRepository_Update_NotFound(t *testing.T) {
	repo := NewTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)

	err := repo.Update(todoEntity)
	if err != todo.ErrTodoNotFound {
		t.Errorf("Update() expected ErrTodoNotFound, got %v", err)
	}
}

func TestTodoRepository_Delete(t *testing.T) {
	repo := NewTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	err := repo.Delete(todoEntity.ID())
	if err != nil {
		t.Fatalf("Delete() unexpected error: %v", err)
	}

	// Verify deleted
	_, err = repo.FindByID(todoEntity.ID())
	if err != todo.ErrTodoNotFound {
		t.Errorf("Delete() todo still exists")
	}
}

func TestTodoRepository_Delete_NotFound(t *testing.T) {
	repo := NewTodoRepository()

	id := todo.NewTodoID()
	err := repo.Delete(id)
	if err != todo.ErrTodoNotFound {
		t.Errorf("Delete() expected ErrTodoNotFound, got %v", err)
	}
}
