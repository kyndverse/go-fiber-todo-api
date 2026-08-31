package service

import (
	"context"
	"math"

	"github.com/IhsanJati/go-fiber-todo-api/internal/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type todoServiceImpl struct {
	Log      *logrus.Logger
	Repo     repository.TodoRepository
	Validate *validator.Validate
}

func NewTodoService(logger *logrus.Logger, repo repository.TodoRepository, validate *validator.Validate) TodoService {
	return &todoServiceImpl{
		Log:      logger,
		Repo:     repo,
		Validate: validate,
	}
}

func (s *todoServiceImpl) CreateTodo(ctx context.Context, request *model.TodoCreateRequest) (*model.TodoResponse, error) {
	if err := s.Validate.Struct(request); err != nil {
		s.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	entity := &entity.Todo{
		Description: request.Description,
	}

	result, err := s.Repo.Insert(ctx, entity)
	if err != nil {
		s.Log.WithError(err).Error("error creating todo")
		return nil, err
	}

	return &model.TodoResponse{
		Id:          int(result.Id),
		Description: result.Description,
		IsCompleted: result.IsCompleted,
	}, nil
}

func (s *todoServiceImpl) Update(ctx context.Context, id int32, request *model.TodoUpdateRequest) (*model.TodoResponse, error) {
	if err := s.Validate.Struct(request); err != nil {
		s.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	todo := &entity.Todo{
		Description: request.Description,
		IsCompleted: request.IsCompleted,
	}

	result, err := s.Repo.Update(ctx, id, todo)
	if err != nil {
		s.Log.WithError(err).Error("error updating todo")
		return nil, err
	}

	return &model.TodoResponse{
		Id:          int(result.Id),
		Description: request.Description,
		IsCompleted: request.IsCompleted,
	}, nil
}

func (s *todoServiceImpl) FindAll(ctx context.Context, request *model.TodoFindRequest) ([]model.TodoResponse, *model.PageMetadata, error) {
	if err := s.Validate.Struct(request); err != nil {
		s.Log.WithError(err).Warn("error validating request body")
		return nil, nil, err
	}

	todos, err := s.Repo.FindAll(ctx, request.Page, request.Size)
	if err != nil {
		s.Log.WithError(err).Error("error finding todo")
		return nil, nil, err
	}

	totalItem, err := s.Repo.Count(ctx)
	if err != nil {
		s.Log.WithError(err).Error("error counting todo")
		return nil, nil, err
	}

	totalPage := int64(math.Ceil(
		float64(totalItem) / float64(request.Size),
	))

	paging := &model.PageMetadata{
		Page:      request.Page,
		Size:      request.Size,
		TotalPage: totalPage,
		TotalItem: totalItem,
	}

	var todoResponse []model.TodoResponse
	for _, todo := range todos {
		todoResponse = append(todoResponse, model.TodoResponse{
			Id:          int(todo.Id),
			Description: todo.Description,
			IsCompleted: todo.IsCompleted,
		})
	}

	return todoResponse, paging, nil
}

func (s *todoServiceImpl) FindById(ctx context.Context, id int32) (*model.TodoResponse, error) {
	todo, err := s.Repo.FindById(ctx, id)
	if err != nil {
		s.Log.WithError(err).Error("error finding todo by id")
		return nil, err
	}

	return &model.TodoResponse{
		Id:          int(todo.Id),
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
	}, nil
}

func (s *todoServiceImpl) Delete(ctx context.Context, id int32) error {
	err := s.Repo.Delete(ctx, id)
	if err != nil {
		s.Log.WithError(err).Error("error deleting todo")
		return err
	}

	return nil
}
