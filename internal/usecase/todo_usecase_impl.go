package usecase

import (
	"context"
	"errors"
	"fmt"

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
	if err := t.Validate.Struct(request); err != nil {
		return nil, fmt.Errorf("validate request: %w", err)
	}

	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	todo := &entity.Todo{
		Description: request.Description,
		UserId:      request.UserID,
	}

	if err := t.TodoRepo.Create(tx, todo); err != nil {
		return nil, fmt.Errorf("create todo: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit todo: %w", err)
	}

	t.Log.WithContext(ctx).Info("create todo success")

	return &model.TodoResponse{
		Id:          todo.Id,
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
	}, nil
}

func (t *todoUseCaseImpl) Update(ctx context.Context, request *model.UpdateTodoRequest) (*model.TodoResponse, error) {
	if err := t.Validate.Struct(request); err != nil {
		return nil, fmt.Errorf("validate request: %w", err)
	}

	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	todo := new(entity.Todo)
	if err := t.TodoRepo.FindById(tx, todo, request.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewError(domain.ErrorNotFound, "todo not found")
		}

		return nil, fmt.Errorf("find todo: %w", err)
	}

	todo.Id = request.ID

	if request.Description != nil {
		todo.Description = *request.Description
	}

	if request.IsCompleted != nil {
		todo.IsCompleted = *request.IsCompleted
	}

	if err := t.TodoRepo.Update(tx, todo); err != nil {
		return nil, fmt.Errorf("update todo: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		t.Log.WithError(err).Error("error updating todo")
		return nil, fmt.Errorf("commit todo: %w", err)
	}

	t.Log.WithContext(ctx).Info("update todo success")

	return &model.TodoResponse{
		Id:          todo.Id,
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
	}, nil
}

func (t *todoUseCaseImpl) Get(ctx context.Context, request *model.GetTodoRequest) (*model.TodoResponse, error) {
	if err := t.Validate.Struct(request); err != nil {
		return nil, fmt.Errorf("validate request: %w", err)
	}

	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	todo := new(entity.Todo)
	if err := t.TodoRepo.FindById(tx, todo, request.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewError(domain.ErrorNotFound, "todo not found")
		}
		return nil, fmt.Errorf("find todo: %w", err)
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
			return domain.NewError(domain.ErrorNotFound, "todo not found")
		}

		return fmt.Errorf("find todo: %w", err)
	}

	if err := t.TodoRepo.Delete(tx, todo); err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("commit todo: %w", err)
	}

	t.Log.WithContext(ctx).Info("delete todo success")

	return nil
}

func (t *todoUseCaseImpl) Search(ctx context.Context, request *model.SearchTodoRequest) ([]model.TodoResponse, int64, error) {
	tx := t.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	todos, total, err := t.TodoRepo.Search(tx, request)
	if err != nil {
		return nil, 0, fmt.Errorf("search todo: %w", err)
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
