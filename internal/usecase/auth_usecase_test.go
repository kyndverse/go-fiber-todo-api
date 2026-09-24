package usecase

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// mock user repository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) FindByEmail(tx *gorm.DB, user *entity.User, email string) error {
	args := m.Called(tx, user, email)
	return args.Error(0)
}

func (m *MockUserRepository) Create(tx *gorm.DB, user *entity.User) error {
	args := m.Called(tx, user)
	return args.Error(0)
}

func (m *MockUserRepository) FindById(tx *gorm.DB, user *entity.User, id any) error {
	args := m.Called(tx, user, id)
	return args.Error(0)
}

// mock session repository
type MockSessionRepository struct {
	mock.Mock
}

func (m *MockSessionRepository) Create(ctx context.Context, session *entity.Session, ttl time.Duration) error {
	args := m.Called(ctx, session, ttl)
	return args.Error(0)
}

func (m *MockSessionRepository) Delete(ctx context.Context, sessionID string) error {
	args := m.Called(ctx, sessionID)
	return args.Error(0)
}

func (m *MockSessionRepository) FindByID(ctx context.Context, sessionID string) (*entity.Session, error) {
	args := m.Called(ctx, sessionID)

	session, _ := args.Get(0).(*entity.Session)

	return session, args.Error(1)
}

// helper
func newTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()

	sqlDB, sqlMock, err := sqlmock.New()
	require.NoError(t, err)

	db, err := gorm.Open(
		mysql.New(mysql.Config{
			Conn:                      sqlDB,
			SkipInitializeWithVersion: true,
		}),
		&gorm.Config{
			SkipDefaultTransaction: true,
		},
	)

	require.NoError(t, err)

	return db, sqlMock, sqlDB
}

func newTestLogger() *logrus.Logger {
	logger := logrus.New()

	// Supaya log dari expected errors tidak memenuhi output test.
	logger.SetOutput(io.Discard)

	return logger
}

func hashPassword(t *testing.T, password string) string {
	t.Helper()

	hashed, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.MinCost,
	)

	require.NoError(t, err)

	return string(hashed)
}

func TestAuthUseCase_Register_Success(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	request := &model.RegisterUserRequest{
		Email:    "user@example.com",
		Password: "password123",
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()

	userRepo.
		On(
			"FindByEmail",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			request.Email,
		).
		Return(gorm.ErrRecordNotFound).
		Once()

	userRepo.
		On(
			"Create",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
		).
		Run(func(args mock.Arguments) {
			user := args.Get(1).(*entity.User)

			// Simulasikan database menghasilkan ID.
			user.ID = 1
		}).
		Return(nil).
		Once()

	response, err := authUseCase.Register(
		context.Background(),
		request,
	)

	require.NoError(t, err)
	require.NotNil(t, response)

	require.Equal(t, int32(1), response.ID)
	require.Equal(t, request.Email, response.Email)

	userRepo.AssertExpectations(t)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Register_EmailAlreadyExists(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	request := &model.RegisterUserRequest{
		Email:    "user@example.com",
		Password: "password123",
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	userRepo.
		On(
			"FindByEmail",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			request.Email,
		).
		Return(nil).
		Once()

	response, err := authUseCase.Register(
		context.Background(),
		request,
	)

	require.Error(t, err)
	require.Nil(t, response)

	userRepo.AssertNotCalled(
		t,
		"Create",
		mock.Anything,
		mock.Anything,
	)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Register_ValidationError(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	request := &model.RegisterUserRequest{}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	response, err := authUseCase.Register(
		context.Background(),
		request,
	)

	require.Error(t, err)
	require.Nil(t, response)

	userRepo.AssertNotCalled(
		t,
		"FindByEmail",
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)

	userRepo.AssertNotCalled(
		t,
		"Create",
		mock.Anything,
		mock.Anything,
	)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Register_CreateUserFailed(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	request := &model.RegisterUserRequest{
		Email:    "user@example.com",
		Password: "password123",
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	userRepo.
		On(
			"FindByEmail",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			request.Email,
		).
		Return(gorm.ErrRecordNotFound)

	expectedErr := errors.New("database error")

	userRepo.
		On(
			"Create",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
		).
		Return(expectedErr)

	response, err := authUseCase.Register(
		context.Background(),
		request,
	)

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, response)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Login_Success(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	password := "password123"

	request := &model.LoginRequest{
		Email:    "user@example.com",
		Password: password,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	userRepo.
		On(
			"FindByEmail",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			request.Email,
		).
		Run(func(args mock.Arguments) {
			user := args.Get(1).(*entity.User)

			user.ID = 1
			user.Email = request.Email
			user.Password = hashPassword(t, password)
		}).
		Return(nil).
		Once()

	sessionRepo.
		On(
			"Create",
			mock.Anything,
			mock.MatchedBy(func(session *entity.Session) bool {
				return session.ID != "" &&
					session.UserID == 1 &&
					session.CSRFToken != "" &&
					session.ExpiresAt.After(session.CreatedAt)
			}),
			24*time.Hour,
		).
		Return(nil).
		Once()

	response, sessionID, err := authUseCase.Login(
		context.Background(),
		request,
		"",
	)

	require.NoError(t, err)
	require.NotNil(t, response)

	require.NotEmpty(t, sessionID)

	require.Equal(t, int32(1), response.ID)
	require.Equal(t, request.Email, response.Email)

	sessionRepo.AssertNotCalled(
		t,
		"Delete",
		mock.Anything,
		mock.Anything,
	)

	userRepo.AssertExpectations(t)
	sessionRepo.AssertExpectations(t)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Login_DeleteOldSession(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	password := "password123"

	request := &model.LoginRequest{
		Email:    "user@example.com",
		Password: password,
	}

	oldSessionID := "old-session"

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	userRepo.
		On(
			"FindByEmail",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			request.Email,
		).
		Run(func(args mock.Arguments) {
			user := args.Get(1).(*entity.User)

			user.ID = 1
			user.Email = request.Email
			user.Password = hashPassword(t, password)
		}).
		Return(nil)

	sessionRepo.
		On(
			"Delete",
			mock.Anything,
			oldSessionID,
		).
		Return(nil).
		Once()

	sessionRepo.
		On(
			"Create",
			mock.Anything,
			mock.AnythingOfType("*entity.Session"),
			24*time.Hour,
		).
		Return(nil).
		Once()

	response, newSessionID, err := authUseCase.Login(
		context.Background(),
		request,
		oldSessionID,
	)

	require.NoError(t, err)
	require.NotNil(t, response)
	require.NotEmpty(t, newSessionID)

	require.NotEqual(
		t,
		oldSessionID,
		newSessionID,
	)

	sessionRepo.AssertExpectations(t)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Login_EmailNotFound(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	request := &model.LoginRequest{
		Email:    "notfound@example.com",
		Password: "password123",
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	userRepo.
		On(
			"FindByEmail",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			request.Email,
		).
		Return(gorm.ErrRecordNotFound).
		Once()

	response, sessionID, err := authUseCase.Login(
		context.Background(),
		request,
		"",
	)

	require.Error(t, err)
	require.Nil(t, response)
	require.Empty(t, sessionID)

	sessionRepo.AssertNotCalled(
		t,
		"Create",
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Login_WrongPassword(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	request := &model.LoginRequest{
		Email:    "user@example.com",
		Password: "wrong-password",
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	userRepo.
		On(
			"FindByEmail",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			request.Email,
		).
		Run(func(args mock.Arguments) {
			user := args.Get(1).(*entity.User)

			user.ID = 1
			user.Email = request.Email
			user.Password = hashPassword(
				t,
				"correct-password",
			)
		}).
		Return(nil)

	response, sessionID, err := authUseCase.Login(
		context.Background(),
		request,
		"",
	)

	require.Error(t, err)

	require.Nil(t, response)
	require.Empty(t, sessionID)

	sessionRepo.AssertNotCalled(
		t,
		"Create",
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Login_CreateSessionFailed(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	password := "password123"

	request := &model.LoginRequest{
		Email:    "user@example.com",
		Password: password,
	}

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	userRepo.
		On(
			"FindByEmail",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			request.Email,
		).
		Run(func(args mock.Arguments) {
			user := args.Get(1).(*entity.User)

			user.ID = 1
			user.Email = request.Email
			user.Password = hashPassword(t, password)
		}).
		Return(nil)

	expectedErr := errors.New("redis unavailable")

	sessionRepo.
		On(
			"Create",
			mock.Anything,
			mock.AnythingOfType("*entity.Session"),
			24*time.Hour,
		).
		Return(expectedErr)

	response, sessionID, err := authUseCase.Login(
		context.Background(),
		request,
		"",
	)

	require.ErrorIs(t, err, expectedErr)

	require.Nil(t, response)
	require.Empty(t, sessionID)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestAuthUseCase_Logout_Success(t *testing.T) {
	db, _, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	sessionID := "session-123"

	sessionRepo.
		On(
			"Delete",
			mock.Anything,
			sessionID,
		).
		Return(nil).
		Once()

	err := authUseCase.Logout(
		context.Background(),
		sessionID,
	)

	require.NoError(t, err)

	sessionRepo.AssertExpectations(t)
}

func TestAuthUseCase_Logout_EmptySession(t *testing.T) {
	db, _, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	err := authUseCase.Logout(
		context.Background(),
		"",
	)

	require.NoError(t, err)

	sessionRepo.AssertNotCalled(
		t,
		"Delete",
		mock.Anything,
		mock.Anything,
	)
}

func TestAuthUseCase_Logout_DeleteSessionFailed(t *testing.T) {
	db, _, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	expectedErr := errors.New("redis error")

	sessionRepo.
		On(
			"Delete",
			mock.Anything,
			"session-123",
		).
		Return(expectedErr)

	err := authUseCase.Logout(
		context.Background(),
		"session-123",
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestAuthUseCase_Me_Success(t *testing.T) {
	db, sqlMock, sqlDB := newTestDB(t)
	defer sqlDB.Close()

	userRepo := new(MockUserRepository)
	sessionRepo := new(MockSessionRepository)

	authUseCase := NewAuthUseCase(
		db,
		newTestLogger(),
		userRepo,
		sessionRepo,
		validator.New(),
	)

	userID := int32(1)

	sqlMock.ExpectBegin()
	sqlMock.ExpectRollback()

	userRepo.
		On(
			"FindById",
			mock.Anything,
			mock.AnythingOfType("*entity.User"),
			userID,
		).
		Run(func(args mock.Arguments) {
			user := args.Get(1).(*entity.User)

			user.ID = 1
			user.Email = "user@example.com"
		}).
		Return(nil).
		Once()

	response, err := authUseCase.Me(
		context.Background(),
		userID,
	)

	require.NoError(t, err)
	require.NotNil(t, response)

	require.Equal(t, int32(1), response.ID)
	require.Equal(
		t,
		"user@example.com",
		response.Email,
	)

	require.NoError(t, sqlMock.ExpectationsWereMet())
}

