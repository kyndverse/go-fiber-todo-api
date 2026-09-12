package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	jwtMid "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func NewAuth(jwtSecret string) fiber.Handler {
	authMiddleware := jwtMid.New(jwtMid.Config{
		SigningKey: jwtMid.SigningKey{Key: []byte(jwtSecret)},
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			response := model.ErrorResponse{
				Code:    http.StatusUnauthorized,
				Status:  strings.ToUpper(http.StatusText(http.StatusUnauthorized)),
				Message: "unauthorized",
			}

			return ctx.Status(http.StatusUnauthorized).JSON(response)
		},
	})

	return authMiddleware
}

func ExtractUser() fiber.Handler {
	return func(c fiber.Ctx) error {
		token := jwtMid.FromContext(c)
		if token == nil {
			return fiber.ErrUnauthorized
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return fiber.ErrUnauthorized
		}

		userID, ok := claims["id"].(float64)
		if !ok {
			return fiber.ErrUnauthorized
		}

		ctx := context.WithValue(
			c.Context(),
			auth.UserIDKey,
			int32(userID),
		)

		c.SetContext(ctx)

		return c.Next()
	}
}
