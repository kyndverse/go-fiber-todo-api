package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/IhsanJati/go-fiber-todo-api/internal/domain"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewFiber(config *viper.Viper, log *logrus.Logger) *fiber.App {
	var app = fiber.New(fiber.Config{
		AppName:             config.GetString("app.name"),
		ErrorHandler:        NewErrorHandler(log),
	})

	return app
}

func NewErrorHandler(log *logrus.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		resErr := ErrorHandler(c, err)

		if c.Response().StatusCode() >= 500 {
			log.WithField("request_id", requestid.FromContext(c)).
				WithError(err).
				Error("request failed")
		}
		return resErr
	}
}

func ErrorHandler(c fiber.Ctx, err error) error {
	// JSON binding / parsing error
	if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		return c.Status(fiber.StatusBadRequest).JSON(
			model.ErrorResponse{
				Code:   fiber.StatusBadRequest,
				Status: "BAD_REQUEST",
				Errors: mapBindingError(err),
			},
		)
	}

	// Validation error
	if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
		return c.Status(fiber.StatusBadRequest).JSON(
			model.ErrorResponse{
				Code:   fiber.StatusBadRequest,
				Status: "BAD_REQUEST",
				Errors: mapValidationErrors(validationErrors),
			},
		)
	}

	// App Error
	if appErr, ok := errors.AsType[*domain.AppError](err); ok {
		status := statusFromErrorType(appErr.Type)
		return c.Status(status).JSON(
			model.ErrorResponse{
				Code:    status,
				Status:  string(appErr.Type),
				Message: appErr.Message,
			},
		)
	}

	// Fiber HTTP error
	if fiberError, ok := errors.AsType[*fiber.Error](err); ok {
		return c.Status(fiberError.Code).JSON(
			model.ErrorResponse{
				Code:    fiberError.Code,
				Status:  http.StatusText(fiberError.Code),
				Message: fiberError.Message,
			},
		)
	}

	// Unknown error
	return c.Status(fiber.StatusInternalServerError).JSON(
		model.ErrorResponse{
			Code:    fiber.StatusInternalServerError,
			Status:  "INTERNAL_SERVER_ERROR",
			Message: "Internal server error",
		},
	)
}

func mapValidationErrors(
	errs validator.ValidationErrors,
) map[string][]string {

	result := make(map[string][]string)

	for _, err := range errs {
		field := strings.ToLower(err.Field())

		if err.Param() != "" {
			result[field] = append(result[field], fmt.Sprintf("%s %s", err.Tag(), err.Param()))
		} else {
			result[field] = append(result[field], err.Tag())
		}
	}

	return result
}

func mapBindingError(err error) map[string][]string {
	result := make(map[string][]string)

	if typeError, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		result[typeError.Field] = []string{
			fmt.Sprintf("must be a %s", typeError.Type.Kind()),
		}

		return result
	}

	result["body"] = []string{
		"invalid request body",
	}

	return result
}

func statusFromErrorType(errorType domain.ErrorType) int {
	switch errorType {
	case domain.ErrorBadRequest:
		return fiber.StatusBadRequest

	case domain.ErrorNotFound:
		return fiber.StatusNotFound

	case domain.ErrorConflict:
		return fiber.StatusConflict

	case domain.ErrorUnauthorized:
		return fiber.StatusUnauthorized

	case domain.ErrorForbidden:
		return fiber.StatusForbidden

	default:
		return fiber.StatusInternalServerError
	}
}
