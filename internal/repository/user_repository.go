package repository

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(db *gorm.DB, entity *entity.User) error
	FindByEmail(db *gorm.DB, user *entity.User, email string) error
	FindById(db *gorm.DB, entity *entity.User, id any) error
}
