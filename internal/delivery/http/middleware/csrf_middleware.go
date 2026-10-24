package middleware

import (
	"crypto/subtle"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
)

type CSRFMiddleware struct {
	Log *logrus.Logger
}

func NewCSRFMiddleware(logger *logrus.Logger) *CSRFMiddleware {
	return &CSRFMiddleware{
		Log: logger,
	}
}

func (m *CSRFMiddleware) Protect(c fiber.Ctx) error {

	switch c.Method() {
	case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
		return c.Next()
	}

	session := auth.GetSession(c)
	if session == nil {
		return fiber.ErrUnauthorized
	}

	token := c.Get("X-CSRF-Token")

	if token == "" {
		m.Log.WithContext(c.Context()).
			WithField("reason", "missing_token").
			Warn("csrf rejected")

		return fiber.ErrForbidden
	}

	if subtle.ConstantTimeCompare([]byte(token), []byte(session.CSRFToken)) != 1 {
		m.Log.WithContext(c.Context()).
			WithField("reason", "token_mismatch").
			Warn("csrf rejected")

		return fiber.ErrForbidden
	}

	return c.Next()
}
