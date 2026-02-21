package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/todo-list/controllers"
	"github.com/todo-list/service"
)

// RegisterRoutes registers all API routes with the provided service.
func RegisterRoutes(app *fiber.App, svc service.TodoService) {
	controller := controllers.NewTodoController(svc)

	app.Post("/todos/create", controller.CreateTodo)
	app.Get("/todos/get", controller.GetTodo)
	app.Get("/todos/list", controller.ListTodos)
	app.Put("/todos/update", controller.UpdateTodo)
	app.Delete("/todos/delete", controller.DeleteTodo)
}
