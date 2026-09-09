package repository

import (
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"gorm.io/gorm"
)

type TodoRepository interface {
	Update(db *gorm.DB, entity *entity.Todo) error
	Create(db *gorm.DB, entity *entity.Todo) error
	FindById(db *gorm.DB, entity *entity.Todo, id any) error
	Delete(db *gorm.DB, entity *entity.Todo) error
	Search(db *gorm.DB, request *model.SearchTodoRequest) ([]entity.Todo, int64, error)
}
