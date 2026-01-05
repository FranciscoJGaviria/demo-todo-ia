package todo

import (
	"strings"
	"testing"
)

func TestNewTodoID(t *testing.T) {
	todoID := NewTodoID()
	if todoID.Value() == "" {
		t.Errorf("NewTodoID() returned empty value")
	}
}

func TestTodoIDFromString(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid UUID",
			input:   "550e8400-e29b-41d4-a716-446655440000",
			wantErr: false,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "invalid UUID format",
			input:   "not-a-uuid",
			wantErr: true,
		},
		{
			name:    "whitespace only",
			input:   "   ",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todoID, err := TodoIDFromString(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("TodoIDFromString() expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("TodoIDFromString() unexpected error: %v", err)
				}
				if todoID.Value() == "" {
					t.Errorf("TodoIDFromString() returned empty value")
				}
			}
		})
	}
}

func TestTodoID_Equals(t *testing.T) {
	id1, _ := TodoIDFromString("550e8400-e29b-41d4-a716-446655440000")
	id2, _ := TodoIDFromString("550e8400-e29b-41d4-a716-446655440000")
	id3, _ := TodoIDFromString("660e8400-e29b-41d4-a716-446655440000")

	if !id1.Equals(id2) {
		t.Errorf("Equals() expected true for same IDs")
	}

	if id1.Equals(id3) {
		t.Errorf("Equals() expected false for different IDs")
	}
}

func TestStatusFromString(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Status
		wantErr bool
	}{
		{
			name:    "pending",
			input:   "pending",
			want:    StatusPending,
			wantErr: false,
		},
		{
			name:    "in_progress",
			input:   "in_progress",
			want:    StatusInProgress,
			wantErr: false,
		},
		{
			name:    "completed",
			input:   "completed",
			want:    StatusCompleted,
			wantErr: false,
		},
		{
			name:    "invalid status",
			input:   "invalid",
			want:    StatusPending,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, err := StatusFromString(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("StatusFromString() expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("StatusFromString() unexpected error: %v", err)
				}
				if status != tt.want {
					t.Errorf("StatusFromString() = %v, want %v", status, tt.want)
				}
			}
		})
	}
}

func TestStatus_String(t *testing.T) {
	tests := []struct {
		status Status
		want   string
	}{
		{StatusPending, "pending"},
		{StatusInProgress, "in_progress"},
		{StatusCompleted, "completed"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.status.String(); got != tt.want {
				t.Errorf("Status.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewTitle(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid title",
			input:   "Buy groceries",
			wantErr: false,
		},
		{
			name:    "empty title",
			input:   "",
			wantErr: true,
		},
		{
			name:    "whitespace only",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "too long title",
			input:   strings.Repeat("a", 201),
			wantErr: true,
		},
		{
			name:    "max length title",
			input:   strings.Repeat("a", 200),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, err := NewTitle(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewTitle() expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("NewTitle() unexpected error: %v", err)
				}
				if title.Value() == "" {
					t.Errorf("NewTitle() returned empty value")
				}
			}
		})
	}
}

func TestNewDescription(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid description",
			input:   "This is a description",
			wantErr: false,
		},
		{
			name:    "empty description",
			input:   "",
			wantErr: false,
		},
		{
			name:    "too long description",
			input:   strings.Repeat("a", 2001),
			wantErr: true,
		},
		{
			name:    "max length description",
			input:   strings.Repeat("a", 2000),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewDescription(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewDescription() expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("NewDescription() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestDescription_IsEmpty(t *testing.T) {
	emptyDesc, _ := NewDescription("")
	nonEmptyDesc, _ := NewDescription("Some text")

	if !emptyDesc.IsEmpty() {
		t.Errorf("IsEmpty() expected true for empty description")
	}

	if nonEmptyDesc.IsEmpty() {
		t.Errorf("IsEmpty() expected false for non-empty description")
	}
}
