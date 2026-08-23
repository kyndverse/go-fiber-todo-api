package service

import (
	"context"

	"github.com/IhsanJati/go-fiber-todo-api/internal/todo/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/todo/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/todo/repository"
	"github.com/go-playground/validator/v10"
)

type todoServiceImpl struct {
	Repo     repository.TodoRepository
	Validate *validator.Validate
}

func NewTodoService(repo repository.TodoRepository, validate *validator.Validate) TodoService {
	return &todoServiceImpl{
		Repo:     repo,
		Validate: validate,
	}
}

func (s *todoServiceImpl) CreateTodo(ctx context.Context, request model.TodoCreateRequest) (model.TodoResponse, error) {
	if err := s.Validate.Struct(request); err != nil {
		return model.TodoResponse{}, err
	}

	entity := entity.Todo{
		Description: request.Description,
	}

	result, err := s.Repo.Insert(ctx, entity)
	if err != nil {
		return model.TodoResponse{}, err
	}

	return model.TodoResponse{
		Id:          int(result.Id),
		Description: result.Description,
		IsCompleted: result.IsCompleted,
	}, nil
}

func (s *todoServiceImpl) Update(ctx context.Context, id int32, request model.TodoUpdateRequest) (model.TodoResponse, error) {
	if err := s.Validate.Struct(request); err != nil {
		return model.TodoResponse{}, err
	}

	todo := entity.Todo{
		Description: request.Description,
		IsCompleted: request.IsCompleted,
	}

	result, err := s.Repo.Update(ctx, id, todo)
	if err != nil {
		return model.TodoResponse{}, err
	}

	return model.TodoResponse{
		Id:          int(result.Id),
		Description: request.Description,
		IsCompleted: request.IsCompleted,
	}, nil
}

func (s *todoServiceImpl) FindAll(ctx context.Context) ([]model.TodoResponse, error) {
	todos, err := s.Repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var todoResponse []model.TodoResponse
	for _, todo := range todos {
		todoResponse = append(todoResponse, model.TodoResponse{
			Id:          int(todo.Id),
			Description: todo.Description,
			IsCompleted: todo.IsCompleted,
		})
	}

	return todoResponse, nil
}

func (s *todoServiceImpl) FindById(ctx context.Context, id int32) (model.TodoResponse, error) {
	todo, err := s.Repo.FindById(ctx, id)
	if err != nil {
		return model.TodoResponse{}, err
	}

	return model.TodoResponse{
		Id:          int(todo.Id),
		Description: todo.Description,
		IsCompleted: todo.IsCompleted,
	}, nil
}

func (s *todoServiceImpl) Delete(ctx context.Context, id int32) error {
	err := s.Repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
