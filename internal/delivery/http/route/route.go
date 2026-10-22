package route

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http"
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http/middleware"
	"github.com/gofiber/fiber/v3"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

type RouteConfig struct {
	App              *fiber.App
	TodoController   http.TodoController
	AuthController   http.AuthController
	AuthMiddleware   *middleware.AuthMiddleware
	CSRFMiddleware   *middleware.CSRFMiddleware
	LoggerMiddleware *middleware.RequestLoggerMiddleware
}

func (c *RouteConfig) Setup() {
	c.App.Use(requestid.New())
	c.App.Use(c.LoggerMiddleware.Logger)
	c.App.Use(recoverer.New())

	c.SetupGuestRoute()
	c.SetupAuthRoute()
}

func (c *RouteConfig) SetupGuestRoute() {
	c.App.Post("/api/auth/register", c.AuthController.Register)
	c.App.Post("/api/auth/login", c.AuthController.Login)
}

func (c *RouteConfig) SetupAuthRoute() {
	c.App.Use(c.AuthMiddleware.Authenticate)
	c.App.Use(c.CSRFMiddleware.Protect)

	c.App.Post("/api/auth/logout", c.AuthController.Logout)
	c.App.Get("/api/auth/me", c.AuthController.Me)
	c.App.Get("/api/auth/csrf", c.AuthController.CSRF)

	c.App.Post("/api/todos", c.TodoController.Create)
	c.App.Get("/api/todos", c.TodoController.List)
	c.App.Get("/api/todos/:id", c.TodoController.Get)
	c.App.Patch("/api/todos/:id", c.TodoController.Update)
	c.App.Delete("/api/todos/:id", c.TodoController.Delete)
}
