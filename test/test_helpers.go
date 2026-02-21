package test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/todo-list/models"
)

// SetupMockDB creates a mock database for testing
func SetupMockDB(t *testing.T) (sqlmock.Sqlmock, *sql.DB) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock DB: %v", err)
	}
	return mock, db
}

// TearDownMockDB closes the mock database
func TearDownMockDB(db *sql.DB) {
	db.Close()
}

// GetMockTodoItem returns a sample todo item for testing
func GetMockTodoItem() *models.TodoItem {
	dueDate := time.Now().Add(24 * time.Hour)
	return &models.TodoItem{
		ID:        "test-id-123",
		Task:      "Test Task",
		DueDate:   dueDate,
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// GetMockTodoItems returns a slice of sample todo items
func GetMockTodoItems() []*models.TodoItem {
	dueDate1 := time.Now().Add(24 * time.Hour)
	dueDate2 := time.Now().Add(48 * time.Hour)
	return []*models.TodoItem{
		{
			ID:        "test-id-1",
			Task:      "Task 1",
			DueDate:   dueDate1,
			Completed: false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "test-id-2",
			Task:      "Task 2",
			DueDate:   dueDate2,
			Completed: true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}
}

// GetCreateTodoRequest returns a sample create request
func GetCreateTodoRequest() *models.CreateTodoRequest {
	return &models.CreateTodoRequest{
		Task:    "New Task",
		DueDate: time.Now().Add(24 * time.Hour),
	}
}

// GetUpdateTodoRequest returns a sample update request
func GetUpdateTodoRequest() *models.UpdateTodoRequest {
	dueDate := time.Now().Add(48 * time.Hour)
	completed := true
	return &models.UpdateTodoRequest{
		Task:      StringPointer("Updated Task"),
		DueDate:   &dueDate,
		Completed: &completed,
	}
}

// StringPointer returns a pointer to a string
func StringPointer(s string) *string {
	return &s
}
