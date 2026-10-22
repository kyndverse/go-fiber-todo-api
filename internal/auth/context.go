package auth

import (
	"context"

	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/gofiber/fiber/v3"
)

const (
	userIDKey  = "user_id"
	sessionKey = "session"
)

func WithUserID(c context.Context, userID int32) context.Context {
	return context.WithValue(c, userIDKey, userID)
}

func UserID(c context.Context) int32 {
	id, _ := c.Value(userIDKey).(int32)
	return id
}

func SetUserID(c fiber.Ctx, userID int32) {
	c.Locals(userIDKey, userID)
}

func GetUserID(c fiber.Ctx) int32 {
	return c.Locals(userIDKey).(int32)
}

func SetSession(c fiber.Ctx, session *entity.Session) {
	c.Locals(sessionKey, session)
}

func GetSession(c fiber.Ctx) *entity.Session {
	return c.Locals(sessionKey).(*entity.Session)
}
