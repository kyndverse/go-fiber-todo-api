package repository

import (
	"context"
	"database/sql"

	"github.com/IhsanJati/go-fiber-todo-api/internal/entity"
	"github.com/sirupsen/logrus"
)

type userRepostoryImpl struct {
	DB  *sql.DB
	Log *logrus.Logger
}

func NewUserRepository(db *sql.DB, logger *logrus.Logger) UserRepository {
	return &userRepostoryImpl{
		DB:  db,
		Log: logger,
	}
}

func (repo userRepostoryImpl) Insert(ctx context.Context, user *entity.User) (*entity.User, error) {
	script := "INSERT INTO users (email, password) VALUES (?, ?)"
	result, err := repo.DB.ExecContext(ctx, script, user.Email, user.Password)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	user.ID = int32(id)

	return user, nil
}

func (repo userRepostoryImpl) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	script := "SELECT * FROM users WHERE email = ? LIMIT 1"
	row := repo.DB.QueryRowContext(ctx, script, email)

	user := &entity.User{}
	if err := row.Scan(&user.ID, &user.Email, &user.Password); err != nil {
		return nil, err
	}

	return user, nil
}
