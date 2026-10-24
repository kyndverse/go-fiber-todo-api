package config

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http"
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http/middleware"
	"github.com/IhsanJati/go-fiber-todo-api/internal/delivery/http/route"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/IhsanJati/go-fiber-todo-api/internal/usecase"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB          *gorm.DB
	RedisClient *redis.Client
	App         *fiber.App
	Log         *logrus.Logger
	Validate    *validator.Validate
	Config      *viper.Viper
}

func Bootstrap(config *BootstrapConfig) {
	// Setup repository
	todoRepository := repository.NewTodoRepository(config.Log)
	userRepository := repository.NewUserRepository(config.Log)
	sessionRepository := repository.NewSessionRepository(config.RedisClient)

	// Setup usecase
	todoUseCase := usecase.NewTodoUseCase(config.DB, config.Log, todoRepository, config.Validate)
	authUseCase := usecase.NewAuthUseCase(config.DB, config.Log, userRepository, sessionRepository, config.Validate)

	// Setup controller
	todoController := http.NewTodoController(config.Log, todoUseCase)
	authController := http.NewAuthController(config.Log, authUseCase)

	// Setup middleware
	authMiddleware := middleware.NewAuthMiddleware(config.Log, sessionRepository)
	csrfMiddleware := middleware.NewCSRFMiddleware(config.Log)
	loggerMiddleware := middleware.NewRequestLoggerMiddleware(config.Log)

	routeConfig := route.RouteConfig{
		App:              config.App,
		TodoController:   todoController,
		AuthController:   authController,
		AuthMiddleware:   authMiddleware,
		CSRFMiddleware:   csrfMiddleware,
		LoggerMiddleware: loggerMiddleware,
	}

	routeConfig.Setup()
}
