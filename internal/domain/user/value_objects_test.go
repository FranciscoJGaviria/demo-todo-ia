package user

import (
	"testing"
)

func TestNewUserID(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid user id",
			input:   "user-123",
			wantErr: false,
		},
		{
			name:    "empty user id",
			input:   "",
			wantErr: true,
		},
		{
			name:    "whitespace only",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "too long user id",
			input:   string(make([]byte, 101)),
			wantErr: true,
		},
		{
			name:    "valid with whitespace trimmed",
			input:   "  user-456  ",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID, err := NewUserID(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewUserID() expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("NewUserID() unexpected error: %v", err)
				}
				if userID.Value() == "" {
					t.Errorf("NewUserID() returned empty value")
				}
			}
		})
	}
}

func TestUserID_Value(t *testing.T) {
	userID, _ := NewUserID("user-123")
	if userID.Value() != "user-123" {
		t.Errorf("Value() = %v, want %v", userID.Value(), "user-123")
	}
}

func TestUserID_Equals(t *testing.T) {
	userID1, _ := NewUserID("user-123")
	userID2, _ := NewUserID("user-123")
	userID3, _ := NewUserID("user-456")

	if !userID1.Equals(userID2) {
		t.Errorf("Equals() expected true for same user IDs")
	}

	if userID1.Equals(userID3) {
		t.Errorf("Equals() expected false for different user IDs")
	}
}

func TestUserID_String(t *testing.T) {
	userID, _ := NewUserID("user-789")
	if userID.String() != "user-789" {
		t.Errorf("String() = %v, want %v", userID.String(), "user-789")
	}
}
