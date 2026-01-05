package todo

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// TodoID represents a unique identifier for a TODO
type TodoID struct {
	value string
}

// NewTodoID creates a new TodoID with a generated UUID
func NewTodoID() TodoID {
	return TodoID{value: uuid.New().String()}
}

// TodoIDFromString creates a TodoID from an existing string
func TodoIDFromString(id string) (TodoID, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return TodoID{}, errors.New("todo_id cannot be empty")
	}
	// Validate UUID format
	if _, err := uuid.Parse(id); err != nil {
		return TodoID{}, errors.New("todo_id must be a valid UUID")
	}
	return TodoID{value: id}, nil
}

// Value returns the string value of the TodoID
func (t TodoID) Value() string {
	return t.value
}

// Equals checks if two TodoIDs are equal
func (t TodoID) Equals(other TodoID) bool {
	return t.value == other.value
}

// String implements the Stringer interface
func (t TodoID) String() string {
	return t.value
}

// Status represents the status of a TODO
type Status int

const (
	StatusPending Status = iota
	StatusInProgress
	StatusCompleted
)

// String implements the Stringer interface for Status
func (s Status) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusInProgress:
		return "in_progress"
	case StatusCompleted:
		return "completed"
	default:
		return "unknown"
	}
}

// StatusFromString converts a string to Status
func StatusFromString(s string) (Status, error) {
	switch strings.ToLower(s) {
	case "pending":
		return StatusPending, nil
	case "in_progress":
		return StatusInProgress, nil
	case "completed":
		return StatusCompleted, nil
	default:
		return StatusPending, errors.New("invalid status value")
	}
}

// Title represents a TODO title
type Title struct {
	value string
}

// NewTitle creates a new Title with validation
func NewTitle(title string) (Title, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Title{}, errors.New("title cannot be empty")
	}
	if len(title) > 200 {
		return Title{}, errors.New("title cannot exceed 200 characters")
	}
	return Title{value: title}, nil
}

// Value returns the string value of the Title
func (t Title) Value() string {
	return t.value
}

// String implements the Stringer interface
func (t Title) String() string {
	return t.value
}

// Description represents a TODO description
type Description struct {
	value string
}

// NewDescription creates a new Description with validation
func NewDescription(description string) (Description, error) {
	description = strings.TrimSpace(description)
	if len(description) > 2000 {
		return Description{}, errors.New("description cannot exceed 2000 characters")
	}
	return Description{value: description}, nil
}

// Value returns the string value of the Description
func (d Description) Value() string {
	return d.value
}

// String implements the Stringer interface
func (d Description) String() string {
	return d.value
}

// IsEmpty checks if the description is empty
func (d Description) IsEmpty() bool {
	return d.value == ""
}
