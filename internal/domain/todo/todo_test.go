package todo

import (
	"testing"
	"time"

	"github.com/francisco/demo-todo/internal/domain/user"
)

func TestNewTodo(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")

	todo, err := NewTodo(userID, title, desc)
	if err != nil {
		t.Fatalf("NewTodo() unexpected error: %v", err)
	}

	if todo.ID().Value() == "" {
		t.Errorf("NewTodo() ID is empty")
	}

	if !todo.UserID().Equals(userID) {
		t.Errorf("NewTodo() UserID = %v, want %v", todo.UserID(), userID)
	}

	if todo.Title().Value() != title.Value() {
		t.Errorf("NewTodo() Title = %v, want %v", todo.Title(), title)
	}

	if todo.Status() != StatusPending {
		t.Errorf("NewTodo() Status = %v, want %v", todo.Status(), StatusPending)
	}

	if todo.CreatedAt().IsZero() {
		t.Errorf("NewTodo() CreatedAt is zero")
	}

	if todo.UpdatedAt().IsZero() {
		t.Errorf("NewTodo() UpdatedAt is zero")
	}
}

func TestNewTodo_InvalidUserID(t *testing.T) {
	emptyUserID := user.UserID{}
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")

	_, err := NewTodo(emptyUserID, title, desc)
	if err == nil {
		t.Errorf("NewTodo() expected error for empty user_id")
	}
}

func TestTodo_UpdateTitle(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")
	todo, _ := NewTodo(userID, title, desc)

	oldUpdatedAt := todo.UpdatedAt()
	time.Sleep(1 * time.Millisecond)

	newTitle, _ := NewTitle("Buy groceries and fruits")
	err := todo.UpdateTitle(newTitle)
	if err != nil {
		t.Fatalf("UpdateTitle() unexpected error: %v", err)
	}

	if todo.Title().Value() != newTitle.Value() {
		t.Errorf("UpdateTitle() Title = %v, want %v", todo.Title(), newTitle)
	}

	if !todo.UpdatedAt().After(oldUpdatedAt) {
		t.Errorf("UpdateTitle() UpdatedAt not updated")
	}
}

func TestTodo_UpdateDescription(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")
	todo, _ := NewTodo(userID, title, desc)

	oldUpdatedAt := todo.UpdatedAt()
	time.Sleep(1 * time.Millisecond)

	newDesc, _ := NewDescription("Milk, eggs, and bread")
	err := todo.UpdateDescription(newDesc)
	if err != nil {
		t.Fatalf("UpdateDescription() unexpected error: %v", err)
	}

	if todo.Description().Value() != newDesc.Value() {
		t.Errorf("UpdateDescription() Description = %v, want %v", todo.Description(), newDesc)
	}

	if !todo.UpdatedAt().After(oldUpdatedAt) {
		t.Errorf("UpdateDescription() UpdatedAt not updated")
	}
}

func TestTodo_UpdateStatus(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")
	todo, _ := NewTodo(userID, title, desc)

	err := todo.UpdateStatus(StatusInProgress)
	if err != nil {
		t.Fatalf("UpdateStatus() unexpected error: %v", err)
	}

	if todo.Status() != StatusInProgress {
		t.Errorf("UpdateStatus() Status = %v, want %v", todo.Status(), StatusInProgress)
	}
}

func TestTodo_UpdateStatus_CompletedToOther(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")
	todo, _ := NewTodo(userID, title, desc)

	// Complete the TODO
	todo.Complete()

	// Try to change status from completed
	err := todo.UpdateStatus(StatusPending)
	if err == nil {
		t.Errorf("UpdateStatus() expected error when changing from completed status")
	}
}

func TestTodo_Complete(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")
	todo, _ := NewTodo(userID, title, desc)

	oldUpdatedAt := todo.UpdatedAt()
	time.Sleep(1 * time.Millisecond)

	err := todo.Complete()
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}

	if todo.Status() != StatusCompleted {
		t.Errorf("Complete() Status = %v, want %v", todo.Status(), StatusCompleted)
	}

	if !todo.IsCompleted() {
		t.Errorf("Complete() IsCompleted() = false, want true")
	}

	if !todo.UpdatedAt().After(oldUpdatedAt) {
		t.Errorf("Complete() UpdatedAt not updated")
	}
}

func TestTodo_Complete_AlreadyCompleted(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")
	todo, _ := NewTodo(userID, title, desc)

	todo.Complete()

	err := todo.Complete()
	if err == nil {
		t.Errorf("Complete() expected error when already completed")
	}
}

func TestReconstructTodo(t *testing.T) {
	id := NewTodoID()
	userID, _ := user.NewUserID("user-123")
	title, _ := NewTitle("Buy groceries")
	desc, _ := NewDescription("Milk and eggs")
	status := StatusInProgress
	createdAt := time.Now().Add(-1 * time.Hour)
	updatedAt := time.Now()

	todo := ReconstructTodo(id, userID, title, desc, status, createdAt, updatedAt)

	if !todo.ID().Equals(id) {
		t.Errorf("ReconstructTodo() ID mismatch")
	}

	if !todo.UserID().Equals(userID) {
		t.Errorf("ReconstructTodo() UserID mismatch")
	}

	if todo.Status() != status {
		t.Errorf("ReconstructTodo() Status = %v, want %v", todo.Status(), status)
	}

	if !todo.CreatedAt().Equal(createdAt) {
		t.Errorf("ReconstructTodo() CreatedAt mismatch")
	}

	if !todo.UpdatedAt().Equal(updatedAt) {
		t.Errorf("ReconstructTodo() UpdatedAt mismatch")
	}
}
