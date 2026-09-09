package repository

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type userRepostoryImpl struct {
	Repository[entity.User]
	Log *logrus.Logger
}

func NewUserRepository(logger *logrus.Logger) UserRepository {
	return &userRepostoryImpl{
		Log: logger,
	}
}

func (repo userRepostoryImpl) FindByEmail(db *gorm.DB, user *entity.User, email string) error {
	return db.Where("email = ?", email).First(user).Error
}
