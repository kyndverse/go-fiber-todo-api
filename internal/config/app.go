package config

import (
	"database/sql"

	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http"
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http/route"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/IhsanJati/go-fiber-todo-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/spf13/viper"
)

type BootstrapConfig struct {
	DB       *sql.DB
	App      *fiber.App
	Validate *validator.Validate
	Config   *viper.Viper
}

func Bootstrap(config *BootstrapConfig) {
	// Setup repo
	todoRepository := repository.NewTodoRepository(config.DB)

	// Setup service
	todoService := service.NewTodoService(todoRepository, config.Validate)

	// Setup controller
	todoController := http.NewTodoController(todoService)

	routeConfig := route.RouteConfig{
		App:            config.App,
		TodoController: todoController,
	}

	routeConfig.Setup()
}
