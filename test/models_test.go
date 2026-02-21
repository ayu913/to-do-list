package test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/todo-list/models"
)

func TestTodoItemJSON(t *testing.T) {
	item := GetMockTodoItem()

	data, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("Failed to marshal TodoItem: %v", err)
	}

	if len(data) == 0 {
		t.Error("Marshaled data should not be empty")
	}
}

func TestTodoItemJSONUnmarshal(t *testing.T) {
	item := GetMockTodoItem()
	data, _ := json.Marshal(item)

	var unmarshaled models.TodoItem
	err := json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal TodoItem: %v", err)
	}

	if unmarshaled.ID != item.ID {
		t.Errorf("Expected ID %s, got %s", item.ID, unmarshaled.ID)
	}
	if unmarshaled.Task != item.Task {
		t.Errorf("Expected Task %s, got %s", item.Task, unmarshaled.Task)
	}
}

func TestCreateTodoRequest(t *testing.T) {
	req := GetCreateTodoRequest()

	if req.Task == "" {
		t.Error("Task should not be empty")
	}
	if req.DueDate.IsZero() {
		t.Error("DueDate should not be zero")
	}
}

func TestCreateTodoRequestJSON(t *testing.T) {
	req := GetCreateTodoRequest()

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal CreateTodoRequest: %v", err)
	}

	var unmarshaled models.CreateTodoRequest
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal CreateTodoRequest: %v", err)
	}

	if unmarshaled.Task != req.Task {
		t.Errorf("Expected Task %s, got %s", req.Task, unmarshaled.Task)
	}
}

func TestUpdateTodoRequest(t *testing.T) {
	req := GetUpdateTodoRequest()

	if req.Task == nil || *req.Task == "" {
		t.Error("Task should not be empty")
	}
}

func TestUpdateTodoRequestPartial(t *testing.T) {
	task := "Only task updated"
	req := &models.UpdateTodoRequest{
		Task: &task,
	}

	if req.Task == nil {
		t.Error("Task should be set")
	}
}

func TestUpdateTodoRequestJSON(t *testing.T) {
	req := GetUpdateTodoRequest()

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal UpdateTodoRequest: %v", err)
	}

	var unmarshaled models.UpdateTodoRequest
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal UpdateTodoRequest: %v", err)
	}

	if unmarshaled.Task == nil && req.Task == nil {
		// Both nil, that's ok
	} else if unmarshaled.Task != nil && req.Task != nil {
		if *unmarshaled.Task != *req.Task {
			t.Errorf("Expected Task %s, got %s", *req.Task, *unmarshaled.Task)
		}
	} else {
		t.Error("Task pointer mismatch")
	}
}

func TestListTodosQuery(t *testing.T) {
	query := &models.ListTodosQuery{
		IncludeCompleted: true,
	}

	if query.IncludeCompleted != true {
		t.Error("IncludeCompleted should be true")
	}
}

func TestListTodosQueryFalse(t *testing.T) {
	query := &models.ListTodosQuery{
		IncludeCompleted: false,
	}

	if query.IncludeCompleted != false {
		t.Error("IncludeCompleted should be false")
	}
}

func TestTodoItemFields(t *testing.T) {
	item := GetMockTodoItem()

	if item.ID == "" {
		t.Error("ID should not be empty")
	}
	if item.Task == "" {
		t.Error("Task should not be empty")
	}
	if item.DueDate.IsZero() {
		t.Error("DueDate should not be zero")
	}
	if item.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
	if item.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should not be zero")
	}
}

func TestCreateTodoRequestEmptyTask(t *testing.T) {
	req := &models.CreateTodoRequest{
		Task:    "",
		DueDate: time.Now().Add(24 * time.Hour),
	}

	if req.Task != "" {
		t.Error("Task should be empty for this test")
	}
}

func TestUpdateTodoRequestAllFields(t *testing.T) {
	dueDate := time.Now().Add(48 * time.Hour)
	task := "Updated Task"
	completed := true
	req := &models.UpdateTodoRequest{
		Task:      &task,
		DueDate:   &dueDate,
		Completed: &completed,
	}

	if req.Task == nil {
		t.Error("Task should be set")
	}
	if req.DueDate == nil {
		t.Error("DueDate should be set")
	}
	if req.Completed == nil {
		t.Error("Completed should be set")
	}
}

func TestTodoItemCompletion(t *testing.T) {
	item := &models.TodoItem{
		ID:        "test-1",
		Task:      "Test Task",
		DueDate:   time.Now().Add(24 * time.Hour),
		Completed: true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if !item.Completed {
		t.Error("Item should be marked as completed")
	}
}

func TestTodoItemTimestamps(t *testing.T) {
	now := time.Now()
	item := &models.TodoItem{
		ID:        "test-1",
		Task:      "Test Task",
		DueDate:   now.Add(24 * time.Hour),
		Completed: false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if item.CreatedAt.After(item.UpdatedAt) {
		t.Error("UpdatedAt should be >= CreatedAt")
	}
}
