package http

import (
	"strconv"

	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/service"
	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
)

type todoControllerImpl struct {
	Log     *logrus.Logger
	service service.TodoService
}

func NewTodoController(logger *logrus.Logger, service service.TodoService) TodoController {
	return &todoControllerImpl{
		Log:     logger,
		service: service,
	}
}

func (h *todoControllerImpl) Create(c fiber.Ctx) error {
	request := new(model.TodoCreateRequest)
	if err := c.Bind().Body(request); err != nil {
		h.Log.WithError(err).Warn("error parsing request body")
		return err
	}

	todo, err := h.service.CreateTodo(c.Context(), request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.TodoResponse]{
		Data: todo,
	}

	return c.Status(fiber.StatusCreated).JSON(response)
}

func (h *todoControllerImpl) FindAll(c fiber.Ctx) error {
	request := &model.TodoFindRequest{
		Page: fiber.Query(c, "page", 1),
		Size: fiber.Query(c, "size", 10),
	}

	todos, paging, err := h.service.FindAll(c.Context(), request)
	if err != nil {
		return err
	}

	response := model.WebResponse[[]model.TodoResponse]{
		Data:   todos,
		Paging: paging,
	}

	return c.JSON(response)
}

func (h *todoControllerImpl) FindByID(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil {
		h.Log.WithError(err).Warn("error parsing params")
		return fiber.ErrBadRequest
	}

	todo, err := h.service.FindById(c.Context(), int32(id))
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.TodoResponse]{
		Data: todo,
	}

	return c.JSON(response)
}

func (h *todoControllerImpl) Update(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil {
		h.Log.WithError(err).Warn("error parsing params")
		return fiber.ErrBadRequest
	}

	request := new(model.TodoUpdateRequest)
	if err := c.Bind().Body(request); err != nil {
		return err
	}

	todo, err := h.service.Update(c.Context(), int32(id), request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.TodoResponse]{
		Data: todo,
	}

	return c.JSON(response)
}

func (h *todoControllerImpl) Delete(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil {
		h.Log.WithError(err).Warn("error parsing params")
		return fiber.ErrBadRequest
	}
	if err := h.service.Delete(c.Context(), int32(id)); err != nil {
		return err
	}

	response := model.WebResponse[bool]{
		Message: "Delete successfully!",
		Data:    true,
	}

	return c.JSON(response)
}
