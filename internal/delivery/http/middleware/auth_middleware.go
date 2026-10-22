package middleware

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/gofiber/fiber/v3"
)

type AuthMiddleware struct {
	sessionRepository repository.SessionRepository
}

func NewAuthMiddleware(sessionRepository repository.SessionRepository) *AuthMiddleware {
	return &AuthMiddleware{
		sessionRepository: sessionRepository,
	}
}

func (m *AuthMiddleware) Authenticate(c fiber.Ctx) error {
	sessionID := c.Cookies("session_id")

	if sessionID == "" {
		return fiber.ErrUnauthorized
	}

	session, err := m.sessionRepository.FindByID(c.Context(), sessionID)
	if err != nil {
		return fiber.ErrUnauthorized
	}

	c.SetContext(auth.WithUserID(c.Context(), session.UserID))

	auth.SetUserID(c, session.UserID)
	auth.SetSession(c, session)

	if err := c.Next(); err != nil {
		if herr := c.App().Config().ErrorHandler(c, err); herr != nil {
			_ = c.SendStatus(fiber.StatusInternalServerError)
		}
	}

	return nil
}
