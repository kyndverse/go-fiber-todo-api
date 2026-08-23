package controller

import "github.com/gofiber/fiber/v3"

func RegisterRoute(app *fiber.App, controller TodoController) {
	todo := app.Group("/api/todos")

	todo.Post("/", controller.Create)
	todo.Get("/", controller.FindAll)
	todo.Get("/:id", controller.FindByID)
	todo.Put("/:id", controller.Update)
	todo.Delete("/:id", controller.Delete)
}
