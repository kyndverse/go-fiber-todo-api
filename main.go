package main

import (
	"fmt"
	"log"

	"github.com/IhsanJati/go-fiber-todo-api/internal/config"
	"github.com/IhsanJati/go-fiber-todo-api/internal/todo/controller"
	"github.com/IhsanJati/go-fiber-todo-api/internal/todo/repository"
	"github.com/IhsanJati/go-fiber-todo-api/internal/todo/service"
	"github.com/gofiber/fiber/v3"
)

func main() {
	viperConfig := config.NewViper()
	db := config.NewDatabase(viperConfig)
	validate := config.NewValidator(viperConfig)
	app := config.NewFiber(viperConfig)

	todoRepository := repository.NewTodoRepository(db)
	todoService := service.NewTodoService(todoRepository, validate)
	todoController := controller.NewTodoController(todoService)

	controller.RegisterRoute(app, todoController)

	webPort := viperConfig.GetInt("web.port")
	err := app.Listen(fmt.Sprintf(":%d", webPort), fiber.ListenConfig{
		EnablePrefork: viperConfig.GetBool("prefork"),
	})
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
