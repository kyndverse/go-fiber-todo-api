package http

import (
	"math"
	"strconv"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/usecase"
	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
)

type todoControllerImpl struct {
	Log     *logrus.Logger
	UseCase usecase.TodoUseCase
}

func NewTodoController(logger *logrus.Logger, useCase usecase.TodoUseCase) TodoController {
	return &todoControllerImpl{
		Log:     logger,
		UseCase: useCase,
	}
}

func (t *todoControllerImpl) Create(ctx fiber.Ctx) error {
	request := new(model.CreateTodoRequest)
	if err := ctx.Bind().Body(request); err != nil {
		t.Log.WithError(err).Warn("error parsing request body")
		return err
	}

	request.UserID = auth.GetUserID(ctx)

	todo, err := t.UseCase.Create(ctx.Context(), request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.TodoResponse]{
		Data: todo,
	}

	return ctx.Status(fiber.StatusCreated).JSON(response)
}

func (t *todoControllerImpl) List(ctx fiber.Ctx) error {
	request := &model.SearchTodoRequest{
		Page: fiber.Query(ctx, "page", 1),
		Size: fiber.Query(ctx, "size", 10),
	}

	request.UserID = auth.GetUserID(ctx)

	todos, total, err := t.UseCase.Search(ctx.Context(), request)
	if err != nil {
		return err
	}

	paging := &model.PageMetadata{
		Page:      request.Page,
		Size:      request.Size,
		TotalItem: total,
		TotalPage: int64(math.Ceil(float64(total) / float64(request.Size))),
	}

	response := model.WebResponse[[]model.TodoResponse]{
		Data:   todos,
		Paging: paging,
	}

	return ctx.JSON(response)
}

func (t *todoControllerImpl) Get(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 32)
	if err != nil {
		t.Log.WithError(err).Warn("error parsing params")
		return fiber.ErrBadRequest
	}

	request := &model.GetTodoRequest{
		ID: int32(id),
	}

	todo, err := t.UseCase.Get(ctx, request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.TodoResponse]{
		Data: todo,
	}

	return ctx.JSON(response)
}

func (t *todoControllerImpl) Update(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 32)
	if err != nil {
		t.Log.WithError(err).Warn("error parsing params")
		return fiber.ErrBadRequest
	}

	request := new(model.UpdateTodoRequest)
	if err := ctx.Bind().Body(request); err != nil {
		return err
	}

	request.ID = int32(id)

	todo, err := t.UseCase.Update(ctx, request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.TodoResponse]{
		Data: todo,
	}

	return ctx.JSON(response)
}

func (t *todoControllerImpl) Delete(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 32)
	if err != nil {
		t.Log.WithError(err).Warn("error parsing params")
		return fiber.ErrBadRequest
	}

	request := &model.DeleteTodoRequest{
		ID: int32(id),
	}

	if err := t.UseCase.Delete(ctx, request); err != nil {
		return err
	}

	response := model.WebResponse[bool]{
		Message: "Delete successfully!",
		Data:    true,
	}

	return ctx.JSON(response)
}
