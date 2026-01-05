package usecases

import (
	"errors"
	"strings"
	"testing"

	"github.com/francisco/demo-todo/internal/application/dto"
	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

// Mock repository for testing
type mockTodoRepository struct {
	todos       map[string]*todo.Todo
	saveErr     error
	findErr     error
	updateErr   error
	findByIDErr error
}

func newMockTodoRepository() *mockTodoRepository {
	return &mockTodoRepository{
		todos: make(map[string]*todo.Todo),
	}
}

func (m *mockTodoRepository) Save(t *todo.Todo) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.todos[t.ID().Value()] = t
	return nil
}

func (m *mockTodoRepository) FindByID(id todo.TodoID) (*todo.Todo, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	t, ok := m.todos[id.Value()]
	if !ok {
		return nil, todo.ErrTodoNotFound
	}
	return t, nil
}

func (m *mockTodoRepository) FindByUserID(userID user.UserID) ([]*todo.Todo, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	var result []*todo.Todo
	for _, t := range m.todos {
		if t.UserID().Equals(userID) {
			result = append(result, t)
		}
	}
	return result, nil
}

func (m *mockTodoRepository) Update(t *todo.Todo) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if _, ok := m.todos[t.ID().Value()]; !ok {
		return todo.ErrTodoNotFound
	}
	m.todos[t.ID().Value()] = t
	return nil
}

func (m *mockTodoRepository) Delete(id todo.TodoID) error {
	if _, ok := m.todos[id.Value()]; !ok {
		return todo.ErrTodoNotFound
	}
	delete(m.todos, id.Value())
	return nil
}

func TestCreateTodoUseCase_Execute(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       "Buy groceries",
		Description: "Milk and eggs",
	}

	response, err := useCase.Execute(req)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if response.ID == "" {
		t.Errorf("Execute() response ID is empty")
	}

	if response.UserID != "user-123" {
		t.Errorf("Execute() UserID = %v, want %v", response.UserID, "user-123")
	}

	if response.Title != "Buy groceries" {
		t.Errorf("Execute() Title = %v, want %v", response.Title, "Buy groceries")
	}

	if response.Status != "pending" {
		t.Errorf("Execute() Status = %v, want %v", response.Status, "pending")
	}

	// Verify it was saved
	if len(repo.todos) != 1 {
		t.Errorf("Execute() expected 1 todo in repository, got %v", len(repo.todos))
	}
}

func TestCreateTodoUseCase_Execute_EmptyUserID(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      "",
		Title:       "Buy groceries",
		Description: "Milk and eggs",
	}

	_, err := useCase.Execute(req)
	if err == nil {
		t.Errorf("Execute() expected error for empty user_id")
	}
}

func TestCreateTodoUseCase_Execute_EmptyTitle(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       "",
		Description: "Milk and eggs",
	}

	_, err := useCase.Execute(req)
	if err == nil {
		t.Errorf("Execute() expected error for empty title")
	}
}

func TestCreateTodoUseCase_Execute_TooLongTitle(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       strings.Repeat("a", 201),
		Description: "Milk and eggs",
	}

	_, err := useCase.Execute(req)
	if err == nil {
		t.Errorf("Execute() expected error for too long title")
	}
}

func TestCreateTodoUseCase_Execute_TooLongDescription(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	longDesc := strings.Repeat("a", 2001)

	req := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       "Buy groceries",
		Description: longDesc,
	}

	_, err := useCase.Execute(req)
	if err == nil {
		t.Errorf("Execute() expected error for too long description")
	}
}

func TestCreateTodoUseCase_Execute_TooLongUserID(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      strings.Repeat("a", 101),
		Title:       "Buy groceries",
		Description: "Milk and eggs",
	}

	_, err := useCase.Execute(req)
	if err == nil {
		t.Errorf("Execute() expected error for too long user_id")
	}
}

func TestCreateTodoUseCase_Execute_WhitespaceOnlyUserID(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      "   ",
		Title:       "Buy groceries",
		Description: "Milk and eggs",
	}

	_, err := useCase.Execute(req)
	if err == nil {
		t.Errorf("Execute() expected error for whitespace-only user_id")
	}
}

func TestCreateTodoUseCase_Execute_WhitespaceOnlyTitle(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       "   ",
		Description: "Milk and eggs",
	}

	_, err := useCase.Execute(req)
	if err == nil {
		t.Errorf("Execute() expected error for whitespace-only title")
	}
}

func TestCreateTodoUseCase_Execute_RepositoryError(t *testing.T) {
	repo := newMockTodoRepository()
	repo.saveErr = errors.New("database error")
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       "Buy groceries",
		Description: "Milk and eggs",
	}

	_, err := useCase.Execute(req)
	if err == nil {
		t.Errorf("Execute() expected error from repository")
	}
}

func TestCreateTodoUseCase_Execute_ValidWithEmptyDescription(t *testing.T) {
	repo := newMockTodoRepository()
	useCase := NewCreateTodoUseCase(repo)

	req := dto.CreateTodoRequest{
		UserID:      "user-123",
		Title:       "Buy groceries",
		Description: "",
	}

	response, err := useCase.Execute(req)
	if err != nil {
		t.Fatalf("Execute() unexpected error: %v", err)
	}

	if response.Description != "" {
		t.Errorf("Execute() Description = %v, want empty", response.Description)
	}
}
