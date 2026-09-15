package middleware

import (
	"crypto/subtle"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/gofiber/fiber/v3"
)

type CSRFMiddleware struct{}

func NewCSRFMiddleware() *CSRFMiddleware {
	return &CSRFMiddleware{}
}

func (m *CSRFMiddleware) Protect(c fiber.Ctx) error {

	switch c.Method() {
	case fiber.MethodGet,
		fiber.MethodHead,
		fiber.MethodOptions:
		return c.Next()
	}

	session := auth.GetSession(c)

	token := c.Get("X-CSRF-Token")

	if token == "" {
		return fiber.ErrForbidden
	}

	if subtle.ConstantTimeCompare([]byte(token), []byte(session.CSRFToken)) != 1 {
		return fiber.ErrForbidden
	}

	return c.Next()
}
