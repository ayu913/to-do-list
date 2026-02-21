package service

import (
	"context"
	"errors"

	"github.com/todo-list/models"
)

var (
	ErrNotFound       = errors.New("todo item not found")
	ErrInvalidID      = errors.New("invalid todo id")
	ErrEmptyTask      = errors.New("task cannot be empty")
	ErrInvalidDueDate = errors.New("due date must be in the future")
)

// TodoService defines the interface for todo operations.
type TodoService interface {
	Create(ctx context.Context, task string, dueDate interface{}) (*models.TodoItem, error)
	GetByID(ctx context.Context, id string) (*models.TodoItem, error)
	List(ctx context.Context, includeCompleted bool) ([]*models.TodoItem, error)
	Update(ctx context.Context, id string, updates map[string]interface{}) (*models.TodoItem, error)
	Delete(ctx context.Context, id string) error
}
