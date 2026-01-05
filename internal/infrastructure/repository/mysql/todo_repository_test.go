package mysql

import (
	"database/sql"
	"testing"

	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

// Note: These tests require a running MySQL database
// They can be run with integration test tags or skipped in CI

func setupTestDB(t *testing.T) *sql.DB {
	config := &Config{
		Host:     "localhost",
		Port:     "3306",
		User:     "root",
		Password: "root",
		Database: "todo_db_test",
	}

	db, err := NewConnection(config)
	if err != nil {
		t.Skip("Skipping MySQL integration tests: database not available")
		return nil
	}

	// Clean up test data
	db.Exec("DELETE FROM todos")

	return db
}

func TestMySQLTodoRepository_Save(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewTodoRepository(db)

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

func TestMySQLTodoRepository_FindByUserID(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewTodoRepository(db)

	userID, _ := user.NewUserID("user-123")
	title1, _ := todo.NewTitle("Buy groceries")
	desc1, _ := todo.NewDescription("Milk and eggs")
	todo1, _ := todo.NewTodo(userID, title1, desc1)
	repo.Save(todo1)

	title2, _ := todo.NewTitle("Clean house")
	desc2, _ := todo.NewDescription("Living room")
	todo2, _ := todo.NewTodo(userID, title2, desc2)
	repo.Save(todo2)

	todos, err := repo.FindByUserID(userID)
	if err != nil {
		t.Fatalf("FindByUserID() unexpected error: %v", err)
	}

	if len(todos) != 2 {
		t.Errorf("FindByUserID() returned %v todos, want 2", len(todos))
	}
}

func TestMySQLTodoRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewTodoRepository(db)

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

func TestMySQLTodoRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := NewTodoRepository(db)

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
