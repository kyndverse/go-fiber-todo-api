package repository

import (
	"context"

	todo "github.com/IhsanJati/go-fiber-todo-api/internal/todo/entity"
)

type TodoRepository interface {
	Insert(ctx context.Context, todo todo.Todo) (todo.Todo, error)
	FindById(ctx context.Context, id int32) (todo.Todo, error)
	FindAll(ctx context.Context) ([]todo.Todo, error)
	Update(ctx context.Context, id int32, todo todo.Todo) (todo.Todo, error)
	Delete(ctx context.Context, id int32) error
}
