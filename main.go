package main

import (
	"fmt"

	"github.com/IhsanJati/go-fiber-todo-api/internal/config"
	"github.com/gofiber/fiber/v3"
)

func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	redisClient := config.NewRedisClient(viperConfig, log)
	validate := config.NewValidator(viperConfig)
	app := config.NewFiber(viperConfig, log)

	config.Bootstrap(&config.BootstrapConfig{
		App:         app,
		DB:          db,
		RedisClient: redisClient,
		Config:      viperConfig,
		Validate:    validate,
		Log:         log,
	})
	defer redisClient.Close()

	webPort := viperConfig.GetInt("web.port")
	err := app.Listen(fmt.Sprintf(":%d", webPort), fiber.ListenConfig{
		EnablePrefork: viperConfig.GetBool("prefork"),
	})
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
