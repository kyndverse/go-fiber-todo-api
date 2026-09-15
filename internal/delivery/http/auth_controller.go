package http

import "github.com/gofiber/fiber/v3"

type AuthController interface {
	Register(c fiber.Ctx) error
	Login(c fiber.Ctx) error
	Logout(c fiber.Ctx) error
	Me(c fiber.Ctx) error
	CSRF(c fiber.Ctx) error
}
