package dto

import (
	"strings"
	"testing"

	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

func TestCreateTodoRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		request CreateTodoRequest
		wantErr bool
	}{
		{
			name: "valid request",
			request: CreateTodoRequest{
				UserID:      "user-123",
				Title:       "Buy groceries",
				Description: "Milk and eggs",
			},
			wantErr: false,
		},
		{
			name: "empty user_id",
			request: CreateTodoRequest{
				UserID:      "",
				Title:       "Buy groceries",
				Description: "Milk and eggs",
			},
			wantErr: true,
		},
		{
			name: "empty title",
			request: CreateTodoRequest{
				UserID:      "user-123",
				Title:       "",
				Description: "Milk and eggs",
			},
			wantErr: true,
		},
		{
			name: "empty description is valid",
			request: CreateTodoRequest{
				UserID:      "user-123",
				Title:       "Buy groceries",
				Description: "",
			},
			wantErr: false,
		},
		{
			name: "too long title",
			request: CreateTodoRequest{
				UserID:      "user-123",
				Title:       strings.Repeat("a", 201),
				Description: "Milk and eggs",
			},
			wantErr: true,
		},
		{
			name: "too long description",
			request: CreateTodoRequest{
				UserID:      "user-123",
				Title:       "Buy groceries",
				Description: strings.Repeat("a", 2001),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.wantErr && err == nil {
				t.Errorf("Validate() expected error but got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Validate() unexpected error: %v", err)
			}
		})
	}
}

func TestUpdateTodoRequest_Validate(t *testing.T) {
	validTitle := "Buy groceries"
	validDesc := "Milk and eggs"
	validStatus := "in_progress"
	invalidTitle := ""
	invalidStatus := "invalid"
	tooLongTitle := strings.Repeat("a", 201)
	tooLongDesc := strings.Repeat("a", 2001)

	tests := []struct {
		name    string
		request UpdateTodoRequest
		wantErr bool
	}{
		{
			name: "valid title update",
			request: UpdateTodoRequest{
				Title: &validTitle,
			},
			wantErr: false,
		},
		{
			name: "valid description update",
			request: UpdateTodoRequest{
				Description: &validDesc,
			},
			wantErr: false,
		},
		{
			name: "valid status update",
			request: UpdateTodoRequest{
				Status: &validStatus,
			},
			wantErr: false,
		},
		{
			name: "invalid title",
			request: UpdateTodoRequest{
				Title: &invalidTitle,
			},
			wantErr: true,
		},
		{
			name: "invalid status",
			request: UpdateTodoRequest{
				Status: &invalidStatus,
			},
			wantErr: true,
		},
		{
			name:    "empty request is valid",
			request: UpdateTodoRequest{},
			wantErr: false,
		},
		{
			name: "too long title",
			request: UpdateTodoRequest{
				Title: &tooLongTitle,
			},
			wantErr: true,
		},
		{
			name: "too long description",
			request: UpdateTodoRequest{
				Description: &tooLongDesc,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.wantErr && err == nil {
				t.Errorf("Validate() expected error but got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Validate() unexpected error: %v", err)
			}
		})
	}
}

func TestToTodoResponse(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title, _ := todo.NewTitle("Buy groceries")
	desc, _ := todo.NewDescription("Milk and eggs")
	todoEntity, _ := todo.NewTodo(userID, title, desc)

	response := ToTodoResponse(todoEntity)

	if response.ID == "" {
		t.Errorf("ToTodoResponse() ID is empty")
	}

	if response.UserID != "user-123" {
		t.Errorf("ToTodoResponse() UserID = %v, want %v", response.UserID, "user-123")
	}

	if response.Title != "Buy groceries" {
		t.Errorf("ToTodoResponse() Title = %v, want %v", response.Title, "Buy groceries")
	}

	if response.Status != "pending" {
		t.Errorf("ToTodoResponse() Status = %v, want %v", response.Status, "pending")
	}
}

func TestToTodoResponseList(t *testing.T) {
	userID, _ := user.NewUserID("user-123")
	title1, _ := todo.NewTitle("Buy groceries")
	desc1, _ := todo.NewDescription("Milk and eggs")
	todo1, _ := todo.NewTodo(userID, title1, desc1)

	title2, _ := todo.NewTitle("Clean house")
	desc2, _ := todo.NewDescription("Living room")
	todo2, _ := todo.NewTodo(userID, title2, desc2)

	todos := []*todo.Todo{todo1, todo2}
	responses := ToTodoResponseList(todos)

	if len(responses) != 2 {
		t.Errorf("ToTodoResponseList() length = %v, want %v", len(responses), 2)
	}

	if responses[0].Title != "Buy groceries" {
		t.Errorf("ToTodoResponseList()[0].Title = %v, want %v", responses[0].Title, "Buy groceries")
	}

	if responses[1].Title != "Clean house" {
		t.Errorf("ToTodoResponseList()[1].Title = %v, want %v", responses[1].Title, "Clean house")
	}
}
