package usecases

import (
	"errors"
	"strings"
	"testing"

	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

func TestUpdateTodoUseCase_Execute(t *testing.T) {
	repo := newMockTodoRepository()

	// Create a test todo
	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	// Update title
	newTitle := "Buy groceries and fruits"
	req := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	response, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if response.Title != newTitle {
		t.Errorf("Execute() Title = %v, want %v", response.Title, newTitle)
	}
}

func TestUpdateTodoUseCase_Execute_UpdateDescription(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	newDesc := "Milk, eggs, and bread"
	req := dto.UpdateTodoRequest{
		Description: &newDesc,
	}

	response, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if response.Description != newDesc {
		t.Errorf("Execute() Description = %v, want %v", response.Description, newDesc)
	}
}

func TestUpdateTodoUseCase_Execute_UpdateStatus(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	newStatus := "in_progress"
	req := dto.UpdateTodoRequest{
		Status: &newStatus,
	}

	response, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if response.Status != newStatus {
		t.Errorf("Execute() Status = %v, want %v", response.Status, newStatus)
	}
}

func TestUpdateTodoUseCase_Execute_TodoNotFound(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewUpdateTodoUseCase(repo)

	newTitle := "Buy groceries"
	req := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	_, err := useCase.Execute("550e8400-e29b-41d4-a716-446655440000", req)
	if err == nil {
		t.Errorf("Execute() expected error for non-existent todo")
	}
}

func TestUpdateTodoUseCase_Execute_EmptyTitle(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	invalidTitle := ""
	req := dto.UpdateTodoRequest{
		Title: &invalidTitle,
	}

	_, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err == nil {
		t.Errorf("Execute() expected error for invalid request")
	}
}

func TestUpdateTodoUseCase_Execute_TooLongTitle(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	tooLongTitle := strings.Repeat("a", 201)
	req := dto.UpdateTodoRequest{
		Title: &tooLongTitle,
	}

	_, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err == nil {
		t.Errorf("Execute() expected error for too long title")
	}
}

func TestUpdateTodoUseCase_Execute_TooLongDescription(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	tooLongDesc := strings.Repeat("a", 2001)
	req := dto.UpdateTodoRequest{
		Description: &tooLongDesc,
	}

	_, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err == nil {
		t.Errorf("Execute() expected error for too long description")
	}
}

func TestUpdateTodoUseCase_Execute_InvalidStatus(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	invalidStatus := "invalid_status"
	req := dto.UpdateTodoRequest{
		Status: &invalidStatus,
	}

	_, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err == nil {
		t.Errorf("Execute() expected error for invalid status")
	}
}

func TestUpdateTodoUseCase_Execute_InvalidTodoID(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewUpdateTodoUseCase(repo)

	newTitle := "Buy groceries"
	req := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	_, err := useCase.Execute("invalid-id", req)
	if err == nil {
		t.Errorf("Execute() expected error for invalid todo_id")
	}
}

func TestUpdateTodoUseCase_Execute_RepositoryError(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	repo.updateErr = errors.New("database error")
	useCase := NewUpdateTodoUseCase(repo)

	newTitle := "Buy groceries and fruits"
	req := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	_, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err == nil {
		t.Errorf("Execute() expected error from repository")
	}
}

func TestUpdateTodoUseCase_Execute_FindByIDError(t *testing.T) {
	repo := newMockTodoRepository()
	repo.findByIDErr = errors.New("database error")
	useCase := NewUpdateTodoUseCase(repo)

	newTitle := "Buy groceries"
	req := dto.UpdateTodoRequest{
		Title: &newTitle,
	}

	_, err := useCase.Execute("550e8400-e29b-41d4-a716-446655440000", req)
	if err == nil {
		t.Errorf("Execute() expected error from repository")
	}
}

func TestUpdateTodoUseCase_Execute_WhitespaceTitle(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	whitespaceTitle := "   "
	req := dto.UpdateTodoRequest{
		Title: &whitespaceTitle,
	}

	_, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err == nil {
		t.Errorf("Execute() expected error for whitespace-only title")
	}
}

func TestUpdateTodoUseCase_Execute_AllFieldsUpdate(t *testing.T) {
	repo := newMockTodoRepository()

	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)
	repo.Save(todoEntity)

	useCase := NewUpdateTodoUseCase(repo)

	newTitle := "Buy groceries and fruits"
	newDesc := "Milk, eggs, bread, and apples"
	newStatus := "in_progress"
	req := dto.UpdateTodoRequest{
		Title:       &newTitle,
		Description: &newDesc,
		Status:      &newStatus,
	}

	response, err := useCase.Execute(todoEntity.ID().Value(), req)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if response.Title != newTitle {
		t.Errorf("Execute() Title = %v, want %v", response.Title, newTitle)
	}

	if response.Description != newDesc {
		t.Errorf("Execute() Description = %v, want %v", response.Description, newDesc)
	}

	if response.Status != newStatus {
		t.Errorf("Execute() Status = %v, want %v", response.Status, newStatus)
	}
}
