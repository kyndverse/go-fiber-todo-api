package usecase

import (
	"context"
	"errors"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain"
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type todoUseCaseImpl struct {
	DB       *gorm.DB
	Log      *logrus.Logger
	TodoRepo repository.TodoRepository
	Validate *validator.Validate
}

func NewTodoUseCase(db *gorm.DB, logger *logrus.Logger, todoRepository repository.TodoRepository, validate *validator.Validate) TodoUseCase {
	return &todoUseCaseImpl{
		DB:       db,
		Log:      logger,
		TodoRepo: todoRepository,
		Validate: validate,
	}
}

func (t *todoUseCaseImpl) Create(ctx context.Context, request *model.CreateTodoRequest) (*model.TodoResponse, error) {
	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := t.Validate.Struct(request); err != nil {
		t.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	userId, err := auth.CurrentUserID(ctx)
	if err != nil {
		t.Log.WithError(err).Error("error getting user id from context")
		return nil, err
	}

	todo := &entity.Todo{
		Description: request.Description,
		UserId:      userId,
	}

	if err := t.TodoRepo.Create(tx, todo); err != nil {
		t.Log.WithError(err).Error("error creating todo")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		t.Log.WithError(err).Error("error creating todo")
		return nil, err
	}

	return &model.TodoResponse{
		Id:          todo.Id,
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
	}, nil
}

func (t *todoUseCaseImpl) Update(ctx context.Context, request *model.UpdateTodoRequest) (*model.TodoResponse, error) {
	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := t.Validate.Struct(request); err != nil {
		t.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	todo := new(entity.Todo)
	if err := t.TodoRepo.FindById(tx, todo, request.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			t.Log.WithError(err).Warn("todo not found")
			return nil, domain.NewError(domain.ErrorNotFound, "todo not found")
		}

		t.Log.WithError(err).Error("error finding todo")
		return nil, err
	}

	todo.Id = request.ID

	if request.Description != nil {
		todo.Description = *request.Description
	}

	if request.IsCompleted != nil {
		todo.IsCompleted = *request.IsCompleted
	}

	if err := t.TodoRepo.Update(tx, todo); err != nil {
		t.Log.WithError(err).Error("error updating todo")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		t.Log.WithError(err).Error("error updating todo")
		return nil, err
	}

	return &model.TodoResponse{
		Id:          todo.Id,
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
	}, nil
}

func (t *todoUseCaseImpl) Get(ctx context.Context, request *model.GetTodoRequest) (*model.TodoResponse, error) {
	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := t.Validate.Struct(request); err != nil {
		t.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	todo := new(entity.Todo)
	if err := t.TodoRepo.FindById(tx, todo, request.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			t.Log.WithError(err).Warn("todo not found")
			return nil, domain.NewError(domain.ErrorNotFound, "todo not found")
		}

		t.Log.WithError(err).Error("error finding todo by id")
		return nil, err
	}

	return &model.TodoResponse{
		Id:          todo.Id,
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
	}, nil

}

func (t *todoUseCaseImpl) Delete(ctx context.Context, request *model.DeleteTodoRequest) error {
	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	todo := new(entity.Todo)
	if err := t.TodoRepo.FindById(tx, todo, request.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			t.Log.WithError(err).Warn("todo not found")
			return domain.NewError(domain.ErrorNotFound, "todo not found")
		}

		t.Log.WithError(err).Error("error finding todo")
		return err
	}

	if err := t.TodoRepo.Delete(tx, todo); err != nil {
		t.Log.WithError(err).Error("error deleting todo")
		return err
	}

	if err := tx.Commit().Error; err != nil {
		t.Log.WithError(err).Error("error deleting todo")
		return err
	}

	return nil
}

func (t *todoUseCaseImpl) Search(ctx context.Context, request *model.SearchTodoRequest) ([]model.TodoResponse, int64, error) {
	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	userID, err := auth.CurrentUserID(ctx)
	if err != nil {
		t.Log.WithError(err).Error("error getting user id from context")
		return nil, 0, err
	}

	request.UserID = userID

	todos, total, err := t.TodoRepo.Search(tx, request)
	if err != nil {
		t.Log.WithError(err).Error("error finding todo")
		return nil, 0, err
	}

	responses := make([]model.TodoResponse, len(todos))
	for i, todo := range todos {
		responses[i] = model.TodoResponse{
			Id:          todo.Id,
			Description: todo.Description,
			IsCompleted: todo.IsCompleted,
		}
	}

	return responses, total, nil
}
