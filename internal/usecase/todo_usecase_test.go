package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type MockTodoRepository struct {
	mock.Mock
}

func (m *MockTodoRepository) Create(tx *gorm.DB, todo *entity.Todo) error {
	args := m.Called(tx, todo)

	return args.Error(0)
}

func (m *MockTodoRepository) FindById(tx *gorm.DB, todo *entity.Todo, id any) error {
	args := m.Called(tx, todo, id)

	return args.Error(0)
}

func (m *MockTodoRepository) Update(tx *gorm.DB, todo *entity.Todo) error {
	args := m.Called(tx, todo)

	return args.Error(0)
}

func (m *MockTodoRepository) Delete(tx *gorm.DB, todo *entity.Todo) error {
	args := m.Called(tx, todo)

	return args.Error(0)
}

func (m *MockTodoRepository) Search(tx *gorm.DB, request *model.SearchTodoRequest) ([]entity.Todo, int64, error) {
	args := m.Called(tx, request)

	todos, _ := args.Get(0).([]entity.Todo)

	return todos, args.Get(1).(int64), args.Error(2)
}

func TestTodoUseCase_Create_Success(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.CreateTodoRequest{
		UserID:      1,
		Description: "Belajar unit testing Go",
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()

	todoRepo.
		On(
			"Create",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
		).
		Run(func(args mock.Arguments) {
			todo := args.Get(1).(*entity.Todo)

			// Simulasikan database menghasilkan primary key.
			todo.Id = 1
		}).
		Return(nil).
		Once()

	response, err := todoUseCase.Create(
		context.Background(),
		request,
	)

	require.NoError(t, err)
	require.NotNil(t, response)

	require.Equal(t, int32(1), response.Id)
	require.Equal(t, request.Description, response.Description)
	require.False(t, response.IsCompleted)

	todoRepo.AssertExpectations(t)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Create_ValidationError(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.CreateTodoRequest{}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	response, err := todoUseCase.Create(
		context.Background(),
		request,
	)

	require.Error(t, err)
	require.Nil(t, response)

	todoRepo.AssertNotCalled(
		t,
		"Create",
		mock.Anything,
		mock.Anything,
	)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Create_RepositoryError(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.CreateTodoRequest{
		UserID:      1,
		Description: "Belajar testing",
	}

	expectedErr := errors.New("database error")

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"Create",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
		).
		Return(expectedErr).
		Once()

	response, err := todoUseCase.Create(
		context.Background(),
		request,
	)

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, response)

	todoRepo.AssertExpectations(t)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Get_Success(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.GetTodoRequest{
		ID: 1,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Run(func(args mock.Arguments) {
			todo := args.Get(1).(*entity.Todo)

			todo.Id = 1
			todo.Description = "Belajar Go Testing"
			todo.IsCompleted = false
		}).
		Return(nil).
		Once()

	response, err := todoUseCase.Get(
		context.Background(),
		request,
	)

	require.NoError(t, err)
	require.NotNil(t, response)

	require.Equal(t, request.ID, response.Id)
	require.Equal(
		t,
		"Belajar Go Testing",
		response.Description,
	)
	require.False(t, response.IsCompleted)

	todoRepo.AssertExpectations(t)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Get_NotFound(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.GetTodoRequest{
		ID: 999,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Return(gorm.ErrRecordNotFound).
		Once()

	response, err := todoUseCase.Get(
		context.Background(),
		request,
	)

	require.Error(t, err)
	require.Nil(t, response)

	todoRepo.AssertExpectations(t)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Get_RepositoryError(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.GetTodoRequest{
		ID: 1,
	}

	expectedErr := errors.New("database unavailable")

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Return(expectedErr).
		Once()

	response, err := todoUseCase.Get(
		context.Background(),
		request,
	)

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, response)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Update_Success(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	description := "Todo setelah update"
	completed := true

	request := &model.UpdateTodoRequest{
		ID:          1,
		Description: &description,
		IsCompleted: &completed,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Run(func(args mock.Arguments) {
			todo := args.Get(1).(*entity.Todo)

			todo.Id = request.ID
			todo.Description = "Todo lama"
			todo.IsCompleted = false
		}).
		Return(nil).
		Once()

	todoRepo.
		On(
			"Update",
			mock.Anything,
			mock.MatchedBy(func(todo *entity.Todo) bool {
				return todo.Id == request.ID &&
					todo.Description == description &&
					todo.IsCompleted == completed
			}),
		).
		Return(nil).
		Once()

	response, err := todoUseCase.Update(
		context.Background(),
		request,
	)

	require.NoError(t, err)
	require.NotNil(t, response)

	require.Equal(t, request.ID, response.Id)
	require.Equal(
		t,
		description,
		response.Description,
	)
	require.True(t, response.IsCompleted)

	todoRepo.AssertExpectations(t)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Update_OnlyDescription(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	description := "Description baru"

	request := &model.UpdateTodoRequest{
		ID:          1,
		Description: &description,
		IsCompleted: nil,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Run(func(args mock.Arguments) {
			todo := args.Get(1).(*entity.Todo)

			todo.Id = 1
			todo.Description = "Description lama"
			todo.IsCompleted = true
		}).
		Return(nil)

	todoRepo.
		On(
			"Update",
			mock.Anything,
			mock.MatchedBy(func(todo *entity.Todo) bool {
				return todo.Description == description &&
					todo.IsCompleted == true
			}),
		).
		Return(nil)

	response, err := todoUseCase.Update(
		context.Background(),
		request,
	)

	require.NoError(t, err)

	require.Equal(
		t,
		description,
		response.Description,
	)

	// Harus tetap true karena request tidak mengubahnya.
	require.True(t, response.IsCompleted)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Update_NotFound(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	description := "Update"

	request := &model.UpdateTodoRequest{
		ID:          999,
		Description: &description,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Return(gorm.ErrRecordNotFound).
		Once()

	response, err := todoUseCase.Update(
		context.Background(),
		request,
	)

	require.Error(t, err)
	require.Nil(t, response)

	todoRepo.AssertNotCalled(
		t,
		"Update",
		mock.Anything,
		mock.Anything,
	)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Update_RepositoryError(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	description := "Update"

	request := &model.UpdateTodoRequest{
		ID:          1,
		Description: &description,
	}

	expectedErr := errors.New("database error")

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Run(func(args mock.Arguments) {
			todo := args.Get(1).(*entity.Todo)

			todo.Id = 1
			todo.Description = "Old"
		}).
		Return(nil)

	todoRepo.
		On(
			"Update",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
		).
		Return(expectedErr)

	response, err := todoUseCase.Update(
		context.Background(),
		request,
	)

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, response)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Delete_Success(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.DeleteTodoRequest{
		ID: 1,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Run(func(args mock.Arguments) {
			todo := args.Get(1).(*entity.Todo)

			todo.Id = 1
			todo.Description = "Todo"
		}).
		Return(nil).
		Once()

	todoRepo.
		On(
			"Delete",
			mock.Anything,
			mock.MatchedBy(func(todo *entity.Todo) bool {
				return todo.Id == request.ID
			}),
		).
		Return(nil).
		Once()

	err := todoUseCase.Delete(
		context.Background(),
		request,
	)

	require.NoError(t, err)

	todoRepo.AssertExpectations(t)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Delete_NotFound(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.DeleteTodoRequest{
		ID: 999,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Return(gorm.ErrRecordNotFound).
		Once()

	err := todoUseCase.Delete(
		context.Background(),
		request,
	)

	require.Error(t, err)

	todoRepo.AssertNotCalled(
		t,
		"Delete",
		mock.Anything,
		mock.Anything,
	)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Delete_RepositoryError(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.DeleteTodoRequest{
		ID: 1,
	}

	expectedErr := errors.New("delete failed")

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
			request.ID,
		).
		Run(func(args mock.Arguments) {
			todo := args.Get(1).(*entity.Todo)
			todo.Id = 1
		}).
		Return(nil)

	todoRepo.
		On(
			"Delete",
			mock.Anything,
			mock.AnythingOfType("*entity.Todo"),
		).
		Return(expectedErr)

	err := todoUseCase.Delete(
		context.Background(),
		request,
	)

	require.ErrorIs(t, err, expectedErr)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Search_Success(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.SearchTodoRequest{}

	todos := []entity.Todo{
		{
			Id:          1,
			Description: "Todo 1",
			IsCompleted: false,
		},
		{
			Id:          2,
			Description: "Todo 2",
			IsCompleted: true,
		},
	}

	var total int64 = 2

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"Search",
			mock.Anything,
			request,
		).
		Return(
			todos,
			total,
			nil,
		).
		Once()

	responses, resultTotal, err := todoUseCase.Search(
		context.Background(),
		request,
	)

	require.NoError(t, err)

	require.Len(t, responses, 2)
	require.Equal(t, total, resultTotal)

	require.Equal(t, todos[0].Id, responses[0].Id)
	require.Equal(
		t,
		todos[0].Description,
		responses[0].Description,
	)

	require.Equal(t, todos[1].Id, responses[1].Id)
	require.True(t, responses[1].IsCompleted)

	todoRepo.AssertExpectations(t)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Search_Empty(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.SearchTodoRequest{}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"Search",
			mock.Anything,
			request,
		).
		Return(
			[]entity.Todo{},
			int64(0),
			nil,
		).
		Once()

	responses, total, err := todoUseCase.Search(
		context.Background(),
		request,
	)

	require.NoError(t, err)

	require.Empty(t, responses)
	require.Equal(t, int64(0), total)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}

func TestTodoUseCase_Search_RepositoryError(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	todoRepo := new(MockTodoRepository)

	todoUseCase := NewTodoUseCase(
		db,
		newTestLogger(),
		todoRepo,
		validator.New(),
	)

	request := &model.SearchTodoRequest{}

	expectedErr := errors.New("search failed")

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	todoRepo.
		On(
			"Search",
			mock.Anything,
			request,
		).
		Return(
			[]entity.Todo(nil),
			int64(0),
			expectedErr,
		).
		Once()

	responses, total, err := todoUseCase.Search(
		context.Background(),
		request,
	)

	require.ErrorIs(t, err, expectedErr)

	require.Nil(t, responses)
	require.Equal(t, int64(0), total)

	require.NoError(
		t,
		sqlMock.ExpectationsWereMet(),
	)
}
