package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/spf13/viper"
)

func NewFiber(config *viper.Viper) *fiber.App {
	var app = fiber.New(fiber.Config{
		AppName:      config.GetString("app.name"),
		ErrorHandler: NewErrorHandler(),
	})

	return app
}

func NewErrorHandler() fiber.ErrorHandler {
	return ErrorHandler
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

	// Not found error
	if errors.Is(err, model.ErrTodoNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(
			model.ErrorResponse{
				Code:    fiber.StatusNotFound,
				Status:  "NOT_FOUND",
				Message: err.Error(),
			},
		)
	}

	// Conflict
	if errors.Is(err, model.ErrEmailConflict) {
		return c.Status(fiber.StatusConflict).JSON(
			model.ErrorResponse{
				Code:    fiber.StatusConflict,
				Status:  "CONFLICT",
				Message: err.Error(),
			},
		)
	}

	// Unauthorized
	if errors.Is(err, model.ErrAuth) {
		return c.Status(fiber.StatusUnauthorized).JSON(
			model.ErrorResponse{
				Code:    fiber.StatusUnauthorized,
				Status:  "UNAUTHORIZED",
				Message: err.Error(),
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

	// Fiber HTTP error
	if fiberError, ok := errors.AsType[*fiber.Error](err); ok {
		return c.Status(fiberError.Code).JSON(
			model.ErrorResponse{
				Code:    fiberError.Code,
				Status:  "INTERNAL_SERVER_ERROR",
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
