package main

import (
	"fmt"
	"log"

	"github.com/IhsanJati/go-fiber-todo-api/internal/config"
	"github.com/gofiber/fiber/v3"
)

func main() {
	viperConfig := config.NewViper()
	db := config.NewDatabase(viperConfig)
	validate := config.NewValidator(viperConfig)
	app := config.NewFiber(viperConfig)

	config.Bootstrap(&config.BootstrapConfig{
		App:      app,
		DB:       db,
		Config:   viperConfig,
		Validate: validate,
	})

	webPort := viperConfig.GetInt("web.port")
	err := app.Listen(fmt.Sprintf(":%d", webPort), fiber.ListenConfig{
		EnablePrefork: viperConfig.GetBool("prefork"),
	})
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
