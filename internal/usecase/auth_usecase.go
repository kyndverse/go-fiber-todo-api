package usecase

import (
	"context"

	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
)

type AuthUseCase interface {
	Register(ctx context.Context, request *model.RegisterUserRequest) (*model.RegisterUserResponse, error)
	Login(ctx context.Context, request *model.LoginRequest, oldSessionID string) (*model.LoginResponse, string, error)
	Logout(ctx context.Context, sessionID string) error
	Me(ctx context.Context, userID int32) (*model.UserResponse, error)
}
