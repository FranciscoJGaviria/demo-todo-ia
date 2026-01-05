package mysql

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/domain/user"
)

// TodoRepository is a MySQL implementation of todo.Repository
type TodoRepository struct {
	db *sql.DB
}

// NewTodoRepository creates a new MySQL TodoRepository
func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

// Save persists a new TODO
func (r *TodoRepository) Save(t *todo.Todo) error {
	query := `
		INSERT INTO todos (id, user_id, title, description, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.Exec(
		query,
		t.ID().Value(),
		t.UserID().Value(),
		t.Title().Value(),
		t.Description().Value(),
		t.Status().String(),
		t.CreatedAt(),
		t.UpdatedAt(),
	)

	if err != nil {
		return fmt.Errorf("failed to save todo: %w", err)
	}

	return nil
}

// FindByID retrieves a TODO by its ID
func (r *TodoRepository) FindByID(id todo.TodoID) (*todo.Todo, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM todos
		WHERE id = ?
	`

	var (
		todoID      string
		userIDStr   string
		title       string
		description string
		status      string
		createdAt   time.Time
		updatedAt   time.Time
	)

	err := r.db.QueryRow(query, id.Value()).Scan(
		&todoID,
		&userIDStr,
		&title,
		&description,
		&status,
		&createdAt,
		&updatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, todo.ErrTodoNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find todo: %w", err)
	}

	return reconstructTodoFromDB(todoID, userIDStr, title, description, status, createdAt, updatedAt)
}

// FindByUserID retrieves all TODOs for a specific user
func (r *TodoRepository) FindByUserID(userID user.UserID) ([]*todo.Todo, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM todos
		WHERE user_id = ?
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, userID.Value())
	if err != nil {
		return nil, fmt.Errorf("failed to find todos by user: %w", err)
	}
	defer rows.Close()

	var todos []*todo.Todo
	for rows.Next() {
		var (
			todoID      string
			userIDStr   string
			title       string
			description string
			status      string
			createdAt   time.Time
			updatedAt   time.Time
		)

		if err := rows.Scan(&todoID, &userIDStr, &title, &description, &status, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan todo: %w", err)
		}

		t, err := reconstructTodoFromDB(todoID, userIDStr, title, description, status, createdAt, updatedAt)
		if err != nil {
			return nil, err
		}

		todos = append(todos, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating todos: %w", err)
	}

	return todos, nil
}

// Update updates an existing TODO
func (r *TodoRepository) Update(t *todo.Todo) error {
	query := `
		UPDATE todos
		SET title = ?, description = ?, status = ?, updated_at = ?
		WHERE id = ?
	`

	result, err := r.db.Exec(
		query,
		t.Title().Value(),
		t.Description().Value(),
		t.Status().String(),
		t.UpdatedAt(),
		t.ID().Value(),
	)

	if err != nil {
		return fmt.Errorf("failed to update todo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return todo.ErrTodoNotFound
	}

	return nil
}

// Delete removes a TODO by its ID
func (r *TodoRepository) Delete(id todo.TodoID) error {
	query := `DELETE FROM todos WHERE id = ?`

	result, err := r.db.Exec(query, id.Value())
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return todo.ErrTodoNotFound
	}

	return nil
}

// reconstructTodoFromDB reconstructs a Todo entity from database values
func reconstructTodoFromDB(todoID, userIDStr, title, description, status string, createdAt, updatedAt time.Time) (*todo.Todo, error) {
	id, err := todo.TodoIDFromString(todoID)
	if err != nil {
		return nil, err
	}

	userID, err := user.NewUserID(userIDStr)
	if err != nil {
		return nil, err
	}

	titleVO, err := todo.NewTitle(title)
	if err != nil {
		return nil, err
	}

	descVO, err := todo.NewDescription(description)
	if err != nil {
		return nil, err
	}

	statusVO, err := todo.StatusFromString(status)
	if err != nil {
		return nil, err
	}

	return todo.ReconstructTodo(id, userID, titleVO, descVO, statusVO, createdAt, updatedAt), nil
}
