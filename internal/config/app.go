package config

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http"
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http/middleware"
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http/route"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/IhsanJati/go-fiber-todo-api/internal/usecase"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	App      *fiber.App
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
}

func Bootstrap(config *BootstrapConfig) {
	jwtSecret := config.Config.GetString("jwt.secret")
	jwtExpiration := config.Config.GetDuration("jwt.expiration")

	// Setup repository
	todoRepository := repository.NewTodoRepository(config.Log)
	userRepository := repository.NewUserRepository(config.Log)

	// Setup usecase
	todoUseCase := usecase.NewTodoUseCase(config.DB, config.Log, todoRepository, config.Validate)
	authUseCase := usecase.NewAuthUseCase(config.DB, config.Log, userRepository, config.Validate, jwtSecret, jwtExpiration)

	// Setup controller
	todoController := http.NewTodoController(config.Log, todoUseCase)
	authController := http.NewAuthController(config.Log, authUseCase)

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
