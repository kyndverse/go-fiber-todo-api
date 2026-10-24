package middleware

import (
	"errors"
	"fmt"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type AuthMiddleware struct {
	Log               *logrus.Logger
	SessionRepository repository.SessionRepository
}

func NewAuthMiddleware(logger *logrus.Logger, sessionRepository repository.SessionRepository) *AuthMiddleware {
	return &AuthMiddleware{
		Log:               logger,
		SessionRepository: sessionRepository,
	}
}

func (m *AuthMiddleware) Authenticate(c fiber.Ctx) error {
	sessionID := c.Cookies("session_id")

	if sessionID == "" {
		return fiber.ErrUnauthorized
	}

	session, err := m.SessionRepository.FindByID(c.Context(), sessionID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return fiber.ErrUnauthorized
		}
		return fmt.Errorf("find session: %w", err)
	}

	c.SetContext(auth.WithUserID(c.Context(), session.UserID))

	auth.SetUserID(c, session.UserID)
	auth.SetSession(c, session)

	return c.Next()
}
