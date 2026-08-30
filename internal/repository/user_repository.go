package repository

import (
	"context"

	"github.com/IhsanJati/go-fiber-todo-api/internal/entity"
)

type UserRepository interface {
	Insert(ctx context.Context, user *entity.User) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
}
