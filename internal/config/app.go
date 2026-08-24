package config

import (
	"database/sql"

	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http"
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http/middleware"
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
	jwtSecret := config.Config.GetString("jwt.secret")
	jwtExpiration := config.Config.GetDuration("jwt.expiration")

	// Setup repo
	todoRepository := repository.NewTodoRepository(config.DB)
	userRepository := repository.NewUserRepository(config.DB)

	// Setup service
	todoService := service.NewTodoService(todoRepository, config.Validate)
	authService := service.NewAuthService(userRepository, config.Validate, jwtSecret, jwtExpiration)

	// Setup controller
	todoController := http.NewTodoController(todoService)
	authController := http.NewAuthController(authService)

	// setup middleware
	authMiddleware := middleware.NewAuth(jwtSecret)

	routeConfig := route.RouteConfig{
		App:            config.App,
		TodoController: todoController,
		AuthController: authController,
		AuthMiddleware: authMiddleware,
	}

	routeConfig.Setup()
}
