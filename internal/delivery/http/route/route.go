package route

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http"
	"github.com/gofiber/fiber/v3"
)

type RouteConfig struct {
	App            *fiber.App
	TodoController http.TodoController
	AuthController http.AuthController
	AuthMiddleware fiber.Handler
}

func (c *RouteConfig) Setup() {
	c.SetupGuestRoute()
	c.SetupAuthRoute()
}

func (c *RouteConfig) SetupGuestRoute() {
	c.App.Post("/api/auth/register", c.AuthController.Register)
	c.App.Post("/api/auth/login", c.AuthController.Login)
}

func (c *RouteConfig) SetupAuthRoute() {
	c.App.Use(c.AuthMiddleware)
	c.App.Post("/api/todos", c.TodoController.Create)
	c.App.Get("/api/todos", c.TodoController.FindAll)
	c.App.Get("/api/todos/:id", c.TodoController.FindByID)
	c.App.Put("/api/todos/:id", c.TodoController.Update)
	c.App.Delete("/api/todos/:id", c.TodoController.Delete)
}
