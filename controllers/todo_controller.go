package controllers

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/todo-list/models"
	"github.com/todo-list/service"
	"github.com/todo-list/utils"
)

// TodoController handles HTTP requests for todo operations.
type TodoController struct {
	service service.TodoService
}

// NewTodoController creates a new TodoController.
func NewTodoController(svc service.TodoService) *TodoController {
	return &TodoController{service: svc}
}

// CreateTodo handles POST requests to create a new todo item.
func (c *TodoController) CreateTodo(ctx *fiber.Ctx) error {
	var req models.CreateTodoRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.WriteError(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Task == "" {
		return utils.WriteError(ctx, fiber.StatusBadRequest, "Task cannot be empty")
	}

	if req.DueDate.Before(time.Now()) {
		return utils.WriteError(ctx, fiber.StatusBadRequest, "Due date must be in the future")
	}

	appCtx, cancel := context.WithTimeout(context.Background(), utils.GetContextTimeout())
	defer cancel()

	item, err := c.service.Create(appCtx, req.Task, req.DueDate)
	if err != nil {
		return utils.WriteError(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.WriteJSON(ctx, fiber.StatusCreated, item)
}

// GetTodo handles GET requests to retrieve a single todo item.
func (c *TodoController) GetTodo(ctx *fiber.Ctx) error {
	id := utils.GetQuery(ctx, "id")
	if id == "" {
		return utils.WriteError(ctx, fiber.StatusBadRequest, "ID is required")
	}

	appCtx, cancel := context.WithTimeout(context.Background(), utils.GetContextTimeout())
	defer cancel()

	item, err := c.service.GetByID(appCtx, id)
	if err == service.ErrNotFound {
		return utils.WriteError(ctx, fiber.StatusNotFound, "Todo item not found")
	}
	if err != nil {
		return utils.WriteError(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.WriteJSON(ctx, fiber.StatusOK, item)
}

// ListTodos handles GET requests to retrieve all todo items.
func (c *TodoController) ListTodos(ctx *fiber.Ctx) error {
	includeCompleted := utils.IsIncludeCompleted(ctx)

	appCtx, cancel := context.WithTimeout(context.Background(), utils.GetContextTimeout())
	defer cancel()

	items, err := c.service.List(appCtx, includeCompleted)
	if err != nil {
		return utils.WriteError(ctx, fiber.StatusInternalServerError, err.Error())
	}

	if items == nil {
		items = []*models.TodoItem{}
	}

	return utils.WriteJSON(ctx, fiber.StatusOK, items)
}

// UpdateTodo handles PUT requests to update a todo item.
func (c *TodoController) UpdateTodo(ctx *fiber.Ctx) error {
	id := utils.GetQuery(ctx, "id")
	if id == "" {
		return utils.WriteError(ctx, fiber.StatusBadRequest, "ID is required")
	}

	var req models.UpdateTodoRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.WriteError(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	updates := make(map[string]interface{})
	if req.Task != nil {
		updates["task"] = *req.Task
	}
	if req.DueDate != nil {
		updates["due_date"] = *req.DueDate
	}
	if req.Completed != nil {
		updates["completed"] = *req.Completed
	}

	appCtx, cancel := context.WithTimeout(context.Background(), utils.GetContextTimeout())
	defer cancel()

	item, err := c.service.Update(appCtx, id, updates)
	if err == service.ErrNotFound {
		return utils.WriteError(ctx, fiber.StatusNotFound, "Todo item not found")
	}
	if err != nil {
		return utils.WriteError(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.WriteJSON(ctx, fiber.StatusOK, item)
}

// DeleteTodo handles DELETE requests to remove a todo item.
func (c *TodoController) DeleteTodo(ctx *fiber.Ctx) error {
	id := utils.GetQuery(ctx, "id")
	if id == "" {
		return utils.WriteError(ctx, fiber.StatusBadRequest, "ID is required")
	}

	appCtx, cancel := context.WithTimeout(context.Background(), utils.GetContextTimeout())
	defer cancel()

	err := c.service.Delete(appCtx, id)
	if err == service.ErrNotFound {
		return utils.WriteError(ctx, fiber.StatusNotFound, "Todo item not found")
	}
	if err != nil {
		return utils.WriteError(ctx, fiber.StatusInternalServerError, err.Error())
	}

	ctx.Status(fiber.StatusNoContent)
	return nil
}
