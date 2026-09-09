package usecase

import (
	"context"

	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
)

type AuthUseCase interface {
	Register(ctx context.Context, request *model.RegisterUserRequest) (*model.RegisterUserResponse, error)
	Login(ctx context.Context, request *model.LoginRequest) (*model.LoginResponse, error)
}
