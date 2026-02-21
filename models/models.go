package models

import (
	"time"
)

type TodoItem struct {
	ID        string    `json:"id"`
	Task      string    `json:"task"`
	DueDate   time.Time `json:"due_date"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateTodoRequest struct {
	Task    string    `json:"task"`
	DueDate time.Time `json:"due_date"`
}

type UpdateTodoRequest struct {
	Task      *string    `json:"task,omitempty"`
	DueDate   *time.Time `json:"due_date,omitempty"`
	Completed *bool      `json:"completed,omitempty"`
}

type ListTodosQuery struct {
	IncludeCompleted bool
}
