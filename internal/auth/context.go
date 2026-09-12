package auth

import (
	"context"

	"github.com/IhsanJati/go-fiber-todo-api/internal/domain"
)

const UserIDKey string = "userID"

func CurrentUserID(ctx context.Context) (int32, error) {
	userID, ok := ctx.Value(UserIDKey).(int32)

	if !ok {
		return 0, domain.NewError(domain.ErrorUnauthorized, "unauthorized")
	}

	return userID, nil
}
