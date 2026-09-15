package auth

import (
	"github.com/gofiber/fiber/v3"
)

const userIDKey = "user_id"

func SetUserID(c fiber.Ctx, userID int32) {
	c.Locals(userIDKey, userID)
}

func GetUserID(c fiber.Ctx) int32 {
	return c.Locals(userIDKey).(int32)
}
