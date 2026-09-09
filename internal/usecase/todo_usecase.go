package usecase

import (
	"context"

	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
)

type TodoUseCase interface {
	Create(ctx context.Context, request *model.CreateTodoRequest) (*model.TodoResponse, error)
	Update(ctx context.Context, request *model.UpdateTodoRequest) (*model.TodoResponse, error)
	Get(ctx context.Context, request *model.GetTodoRequest) (*model.TodoResponse, error)
	Search(ctx context.Context, request *model.SearchTodoRequest) ([]model.TodoResponse, int64, error)
	Delete(ctx context.Context, request *model.DeleteTodoRequest) error
}
