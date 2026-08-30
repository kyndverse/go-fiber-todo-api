package service

import (
	"context"

	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
)

type TodoService interface {
	CreateTodo(ctx context.Context, request *model.TodoCreateRequest) (*model.TodoResponse, error)
	FindById(ctx context.Context, id int32) (*model.TodoResponse, error)
	FindAll(ctx context.Context, request *model.TodoFindRequest) ([]model.TodoResponse, *model.PageMetadata, error)
	Update(ctx context.Context, id int32, request *model.TodoUpdateRequest) (*model.TodoResponse, error)
	Delete(ctx context.Context, id int32) error
}
