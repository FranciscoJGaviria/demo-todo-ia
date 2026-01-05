package user

import (
	"errors"
	"strings"
)

// UserID represents a unique identifier for a user
type UserID struct {
	value string
}

// NewUserID creates a new UserID with validation
func NewUserID(id string) (UserID, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return UserID{}, errors.New("user_id cannot be empty")
	}
	if len(id) > 100 {
		return UserID{}, errors.New("user_id cannot exceed 100 characters")
	}
	return UserID{value: id}, nil
}

// Value returns the string value of the UserID
func (u UserID) Value() string {
	return u.value
}

// Equals checks if two UserIDs are equal
func (u UserID) Equals(other UserID) bool {
	return u.value == other.value
}

// String implements the Stringer interface
func (u UserID) String() string {
	return u.value
}
