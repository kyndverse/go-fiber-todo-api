package http

import (
	"context"
	"net/http"
	"time"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/usecase"
	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
)

type authControllerImpl struct {
	Log         *logrus.Logger
	AuthUseCase usecase.AuthUseCase
}

func NewAuthController(logger *logrus.Logger, authUseCase usecase.AuthUseCase) AuthController {
	return &authControllerImpl{
		Log:         logger,
		AuthUseCase: authUseCase,
	}
}

func (ac authControllerImpl) Register(c fiber.Ctx) error {
	request := new(model.RegisterUserRequest)
	if err := c.Bind().Body(request); err != nil {
		ac.Log.WithError(err).Warn("error parsing request body")
		return err
	}

	user, err := ac.AuthUseCase.Register(c.Context(), request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.RegisterUserResponse]{
		Data: user,
	}

	return c.Status(http.StatusCreated).JSON(response)
}

func (ac authControllerImpl) Login(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 15*time.Second)
	defer cancel()

	request := new(model.LoginRequest)
	if err := c.Bind().Body(request); err != nil {
		ac.Log.WithError(err).Warn("error parsing request body")
		return err
	}

	oldSessionID := c.Cookies("session_id")

	user, sessionId, err := ac.AuthUseCase.Login(ctx, request, oldSessionID)
	if err != nil {
		return err
	}

	c.Cookie(&fiber.Cookie{
		Name:     "session_id",
		Value:    sessionId,
		Path:     "/",
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		MaxAge:   86400,
	})

	response := model.WebResponse[*model.LoginResponse]{
		Data: user,
	}

	return c.Status(http.StatusOK).JSON(response)
}

func (ac *authControllerImpl) Logout(c fiber.Ctx) error {
	sessionID := c.Cookies("session_id")

	if err := ac.AuthUseCase.Logout(c.Context(), sessionID); err != nil {
		return fiber.ErrUnauthorized
	}

	c.Cookie(&fiber.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})

	response := model.WebResponse[*model.LoginResponse]{
		Message: "Log out successfully!",
	}

	return c.Status(http.StatusOK).JSON(response)
}

func (ac *authControllerImpl) Me(c fiber.Ctx) error {
	userID := auth.GetUserID(c)

	user, err := ac.AuthUseCase.Me(c.Context(), userID)
	if err != nil {
		return fiber.ErrUnauthorized
	}

	response := model.WebResponse[*model.UserResponse]{
		Data: user,
	}

	return c.Status(http.StatusOK).JSON(response)
}

func (ac *authControllerImpl) CSRF(c fiber.Ctx) error {
	session := auth.GetSession(c)

	response := model.WebResponse[model.CSRFResponse]{
		Data: model.CSRFResponse{
			Csrf_token: session.CSRFToken,
		},
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
