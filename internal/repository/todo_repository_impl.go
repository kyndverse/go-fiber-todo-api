package repository

import (
	"context"
	"database/sql"

	"github.com/IhsanJati/go-fiber-todo-api/internal/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/sirupsen/logrus"
)

type todoRepositoryImpl struct {
	DB  *sql.DB
	Log *logrus.Logger
}

func NewTodoRepository(db *sql.DB, logger *logrus.Logger) TodoRepository {
	return &todoRepositoryImpl{
		DB:  db,
		Log: logger,
	}
}

func (repo *todoRepositoryImpl) Insert(ctx context.Context, todo *entity.Todo) (*entity.Todo, error) {
	script := "INSERT INTO todos(description) VALUES (?)"
	result, err := repo.DB.ExecContext(ctx, script, todo.Description)

	if err != nil {
		return todo, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return todo, err
	}

	todo.Id = int32(id)

	return todo, nil
}

func (repo *todoRepositoryImpl) FindById(ctx context.Context, id int32) (*entity.Todo, error) {
	script := "SELECT id, description, is_completed FROM todos WHERE id = ?"
	rows, err := repo.DB.QueryContext(ctx, script, id)

	todo := &entity.Todo{}
	if err != nil {
		return todo, err
	}

	defer rows.Close()

	if rows.Next() {
		rows.Scan(&todo.Id, &todo.Description, &todo.IsCompleted)
		return todo, nil
	} else {
		return todo, model.ErrTodoNotFound
	}
}

func (repo *todoRepositoryImpl) FindAll(ctx context.Context, page int, size int) ([]entity.Todo, error) {
	offset := (page - 1) * size

	script := "SELECT * FROM todos LIMIT ? OFFSET ?"
	rows, err := repo.DB.QueryContext(ctx, script, size, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	todos := make([]entity.Todo, 0, size)
	for rows.Next() {
		todo := entity.Todo{}

		if err := rows.Scan(&todo.Id, &todo.Description, &todo.IsCompleted); err != nil {
			return nil, err
		}

		todos = append(todos, todo)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func (repo *todoRepositoryImpl) Update(ctx context.Context, id int32, todo *entity.Todo) (*entity.Todo, error) {
	script := "UPDATE todos SET description = ?, is_completed = ?, WHERE id = ?"
	_, err := repo.DB.ExecContext(ctx, script, todo.Description, todo.IsCompleted, id)
	if err != nil {
		return todo, err
	}
	todo.Id = int32(id)

	return todo, nil
}

func (repo *todoRepositoryImpl) Delete(ctx context.Context, id int32) error {
	script := "DELETE FROM todos WHERE id = ?"
	result, err := repo.DB.ExecContext(ctx, script, id)
	if err != nil {
		return err
	}

	row, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if row == 0 {
		return model.ErrTodoNotFound
	}

	return nil
}

func (repo *todoRepositoryImpl) Count(ctx context.Context) (int64, error) {
	script := `SELECT COUNT(*) FROM todos`

	var total int64

	err := repo.DB.QueryRowContext(ctx, script).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}
