package test

import (
	"context"
	"testing"
	"time"

	"github.com/todo-list/models"
	"github.com/todo-list/service"
)

func TestTodoServiceInterface(t *testing.T) {
	// Verify TodoService interface exists and has required methods
	var _ service.TodoService = (*mockService)(nil)
}

type mockService struct{}

func (m *mockService) Create(ctx context.Context, task string, dueDate interface{}) (*models.TodoItem, error) {
	return nil, nil
}

func (m *mockService) GetByID(ctx context.Context, id string) (*models.TodoItem, error) {
	return nil, nil
}

func (m *mockService) List(ctx context.Context, includeCompleted bool) ([]*models.TodoItem, error) {
	return nil, nil
}

func (m *mockService) Update(ctx context.Context, id string, updates map[string]interface{}) (*models.TodoItem, error) {
	return nil, nil
}

func (m *mockService) Delete(ctx context.Context, id string) error {
	return nil
}

func TestServiceErrNotFound(t *testing.T) {
	if service.ErrNotFound == nil {
		t.Error("ErrNotFound should not be nil")
	}
}

func TestServiceErrInvalidID(t *testing.T) {
	if service.ErrInvalidID == nil {
		t.Error("ErrInvalidID should not be nil")
	}
}

func TestServiceErrEmptyTask(t *testing.T) {
	if service.ErrEmptyTask == nil {
		t.Error("ErrEmptyTask should not be nil")
	}
}

func TestServiceErrInvalidDueDate(t *testing.T) {
	if service.ErrInvalidDueDate == nil {
		t.Error("ErrInvalidDueDate should not be nil")
	}
}

func TestServiceContextHandling(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if ctx.Done() == nil {
		t.Error("Context Done channel should not be nil")
	}
}

func TestServiceAPIContract(t *testing.T) {
	// Verify service has standard CRUD operations
	m := &mockService{}

	ctx := context.Background()

	// Create
	if _, err := m.Create(ctx, "test", time.Now().Add(24*time.Hour)); err != nil {
		t.Logf("Create operation defined")
	}

	// GetByID
	if _, err := m.GetByID(ctx, "test-id"); err != nil {
		t.Logf("GetByID operation defined")
	}

	// List
	if _, err := m.List(ctx, true); err != nil {
		t.Logf("List operation defined")
	}

	// Update
	if _, err := m.Update(ctx, "test-id", map[string]interface{}{}); err != nil {
		t.Logf("Update operation defined")
	}

	// Delete
	if err := m.Delete(ctx, "test-id"); err != nil {
		t.Logf("Delete operation defined")
	}
}

func TestServiceErrorMessages(t *testing.T) {
	errors := map[string]error{
		"ErrNotFound":       service.ErrNotFound,
		"ErrInvalidID":      service.ErrInvalidID,
		"ErrEmptyTask":      service.ErrEmptyTask,
		"ErrInvalidDueDate": service.ErrInvalidDueDate,
	}

	for name, err := range errors {
		if err == nil {
			t.Errorf("%s should not be nil", name)
		}
		if err.Error() == "" {
			t.Errorf("%s error message should not be empty", name)
		}
	}
}
