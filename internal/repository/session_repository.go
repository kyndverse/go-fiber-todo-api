package repository

import (
	"context"
	"time"

	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
)

type SessionRepository interface {
	Create(ctx context.Context, session *entity.Session, ttl time.Duration) error
	FindByID(ctx context.Context, sessionID string) (*entity.Session, error)
	Delete(ctx context.Context, sessionID string) error
}
