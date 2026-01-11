package repository

import (
	"database/sql"
	"fmt"

	"github.com/resal/go-htmx-todo/internal/models"
)

// TodoRepository defines the interface for todo operations
type TodoRepository interface {
	GetAll() ([]models.Todo, error)
	GetByID(id int) (*models.Todo, error)
	Create(title string) (*models.Todo, error)
	Update(todo *models.Todo) error
	Delete(id int) error
	ToggleComplete(id int) error
}

// todoRepository is the concrete implementation
type todoRepository struct {
	db *sql.DB
}

// NewTodoRepository creates a new todo repository
func NewTodoRepository(db *sql.DB) TodoRepository {
	return &todoRepository{db: db}
}

// GetAll retrieves all todos
func (r *todoRepository) GetAll() ([]models.Todo, error) {
	query := `SELECT id, title, completed, created_at, updated_at FROM todos ORDER BY created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error querying todos: %w", err)
	}
	defer rows.Close()

	var todos []models.Todo
	for rows.Next() {
		var todo models.Todo
		err := rows.Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("error scanning todo: %w", err)
		}
		todos = append(todos, todo)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating todos: %w", err)
	}

	return todos, nil
}

// GetByID retrieves a single todo by ID
func (r *todoRepository) GetByID(id int) (*models.Todo, error) {
	query := `SELECT id, title, completed, created_at, updated_at FROM todos WHERE id = $1`
	var todo models.Todo
	err := r.db.QueryRow(query, id).Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("todo not found")
		}
		return nil, fmt.Errorf("error querying todo: %w", err)
	}
	return &todo, nil
}

// Create creates a new todo
func (r *todoRepository) Create(title string) (*models.Todo, error) {
	query := `INSERT INTO todos (title) VALUES ($1) RETURNING id, title, completed, created_at, updated_at`
	var todo models.Todo
	err := r.db.QueryRow(query, title).Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("error creating todo: %w", err)
	}
	return &todo, nil
}

// Update updates an existing todo
func (r *todoRepository) Update(todo *models.Todo) error {
	query := `UPDATE todos SET title = $1, completed = $2 WHERE id = $3`
	result, err := r.db.Exec(query, todo.Title, todo.Completed, todo.ID)
	if err != nil {
		return fmt.Errorf("error updating todo: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("todo not found")
	}

	return nil
}

// Delete deletes a todo by ID
func (r *todoRepository) Delete(id int) error {
	query := `DELETE FROM todos WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error deleting todo: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("todo not found")
	}

	return nil
}

// ToggleComplete toggles the completed status of a todo
func (r *todoRepository) ToggleComplete(id int) error {
	query := `UPDATE todos SET completed = NOT completed WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error toggling todo: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("todo not found")
	}

	return nil
}
