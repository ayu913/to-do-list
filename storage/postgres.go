package storage

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/todo-list/models"
	"github.com/todo-list/service"
)

// PostgresStorage implements TodoService using PostgreSQL.
type PostgresStorage struct {
	db *sql.DB
}

// NewPostgresStorage creates a new PostgreSQL storage instance.
func NewPostgresStorage(db *sql.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

// InitializeDatabase initializes the PostgreSQL database connection and schema.
func InitializeDatabase(dbURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	schema := `
		CREATE TABLE IF NOT EXISTS todos (
			id VARCHAR(36) PRIMARY KEY,
			task TEXT NOT NULL,
			due_date TIMESTAMP NOT NULL,
			completed BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)
	`

	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}

	return db, nil
}

// Create adds a new todo item to the database.
func (s *PostgresStorage) Create(ctx context.Context, task string, dueDate interface{}) (*models.TodoItem, error) {
	if task == "" {
		return nil, service.ErrEmptyTask
	}

	due, ok := dueDate.(time.Time)
	if !ok {
		return nil, service.ErrInvalidDueDate
	}

	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO todos (id, task, due_date, completed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := s.db.ExecContext(ctx, query, id, task, due, false, now, now)
	if err != nil {
		return nil, err
	}

	return &models.TodoItem{
		ID:        id,
		Task:      task,
		DueDate:   due,
		Completed: false,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// GetByID retrieves a todo item from the database by ID.
func (s *PostgresStorage) GetByID(ctx context.Context, id string) (*models.TodoItem, error) {
	if id == "" {
		return nil, service.ErrInvalidID
	}

	query := `
		SELECT id, task, due_date, completed, created_at, updated_at
		FROM todos
		WHERE id = $1
	`

	item := &models.TodoItem{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID, &item.Task, &item.DueDate, &item.Completed,
		&item.CreatedAt, &item.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, service.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return item, nil
}

// List retrieves all todo items from the database, optionally including completed ones.
func (s *PostgresStorage) List(ctx context.Context, includeCompleted bool) ([]*models.TodoItem, error) {
	query := `
		SELECT id, task, due_date, completed, created_at, updated_at
		FROM todos
	`

	if !includeCompleted {
		query += ` WHERE completed = false`
	}

	query += ` ORDER BY due_date ASC`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*models.TodoItem
	for rows.Next() {
		item := &models.TodoItem{}
		err := rows.Scan(
			&item.ID, &item.Task, &item.DueDate, &item.Completed,
			&item.CreatedAt, &item.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].DueDate.Before(items[j].DueDate)
	})

	return items, nil
}

// Update modifies an existing todo item in the database.
func (s *PostgresStorage) Update(ctx context.Context, id string, updates map[string]interface{}) (*models.TodoItem, error) {
	if id == "" {
		return nil, service.ErrInvalidID
	}

	item, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if task, ok := updates["task"].(string); ok && task != "" {
		item.Task = task
	}

	if dueDate, ok := updates["due_date"].(time.Time); ok {
		item.DueDate = dueDate
	}

	if completed, ok := updates["completed"].(bool); ok {
		item.Completed = completed
	}

	item.UpdatedAt = time.Now()

	query := `
		UPDATE todos
		SET task = $1, due_date = $2, completed = $3, updated_at = $4
		WHERE id = $5
	`

	_, err = s.db.ExecContext(ctx, query, item.Task, item.DueDate, item.Completed, item.UpdatedAt, id)
	if err != nil {
		return nil, err
	}

	return item, nil
}

// Delete removes a todo item from the database.
func (s *PostgresStorage) Delete(ctx context.Context, id string) error {
	if id == "" {
		return service.ErrInvalidID
	}

	result, err := s.db.ExecContext(ctx, "DELETE FROM todos WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return service.ErrNotFound
	}

	return nil
}
