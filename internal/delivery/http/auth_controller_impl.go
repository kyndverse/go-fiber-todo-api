package http

import (
	"context"
	"net/http"
	"time"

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

	user, err := ac.AuthUseCase.Login(ctx, request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.LoginResponse]{
		Data: user,
	}

	return c.Status(http.StatusOK).JSON(response)
}
