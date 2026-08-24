package middleware

import (
	"net/http"

	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	jwtMid "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
)

func NewAuth(jwtSecret string) fiber.Handler {
	authMiddleware := jwtMid.New(jwtMid.Config{
		SigningKey: jwtMid.SigningKey{Key: []byte(jwtSecret)},
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			response := model.ErrorResponse{
				Code:    http.StatusUnauthorized,
				Status:  http.StatusText(http.StatusUnauthorized),
				Message: "unauthorized",
			}

			return ctx.Status(http.StatusUnauthorized).JSON(response)
		},
	})

	return authMiddleware
}
