package repository

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type todoRepositoryImpl struct {
	Repository[entity.Todo]
	Log *logrus.Logger
}

func NewTodoRepository(logger *logrus.Logger) TodoRepository {
	return &todoRepositoryImpl{
		Log: logger,
	}
}

func (t *todoRepositoryImpl) Search(db *gorm.DB, request *model.SearchTodoRequest) ([]entity.Todo, int64, error) {
	var todos []entity.Todo
	if err := db.Where("user_id = ?", request.UserID).Offset((request.Page - 1) * request.Size).Limit(request.Size).Find(&todos).Error; err != nil {
		return nil, 0, err
	}

	var total int64
	if err := db.Model(&entity.Todo{}).Where("user_id = ?", request.UserID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	return todos, total, nil
}
