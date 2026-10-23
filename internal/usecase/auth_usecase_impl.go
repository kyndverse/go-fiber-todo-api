package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain"
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type authUseCaseImpl struct {
	DB          *gorm.DB
	Log         *logrus.Logger
	UserRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	Validate    *validator.Validate
}

func NewAuthUseCase(db *gorm.DB, logger *logrus.Logger, userRepo repository.UserRepository, sessionRepo repository.SessionRepository, validate *validator.Validate) AuthUseCase {
	return &authUseCaseImpl{
		DB:          db,
		Log:         logger,
		UserRepo:    userRepo,
		sessionRepo: sessionRepo,
		Validate:    validate,
	}
}

func (s *authUseCaseImpl) Register(ctx context.Context, request *model.RegisterUserRequest) (*model.RegisterUserResponse, error) {
	if err := s.Validate.Struct(request); err != nil {
		return nil, fmt.Errorf("validate register request: %w", err)
	}

	tx := s.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	var user entity.User
	err := s.UserRepo.FindByEmail(tx, &user, request.Email)

	if err == nil {
		return nil, domain.NewError(domain.ErrorConflict, "email already used")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find user: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash register password: %w", err)
	}

	user.Password = string(hashedPassword)
	user.Email = request.Email

	if err := s.UserRepo.Create(tx, &user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("commit register user: %w", err)
	}

	s.Log.WithContext(ctx).Info("register success")

	return &model.RegisterUserResponse{
		ID:    user.ID,
		Email: user.Email,
	}, nil
}

func (s *authUseCaseImpl) Login(ctx context.Context, request *model.LoginRequest, oldSessionID string) (*model.LoginResponse, string, error) {
	if err := s.Validate.Struct(request); err != nil {
		return nil, "", fmt.Errorf("validate login request: %w", err)
	}

	tx := s.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	user := new(entity.User)
	if err := s.UserRepo.FindByEmail(tx, user, request.Email); err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", fmt.Errorf("find email: %w", err)
		}

		return nil, "", domain.NewError(domain.ErrorUnauthorized, "email or password wrong")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		if !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, "", fmt.Errorf("compare password: %w", err)
		}

		s.Log.WithContext(ctx).WithFields(logrus.Fields{
			"reason": "invalid_password",
		}).Warn("login failed")

		return nil, "", domain.NewError(domain.ErrInvalidCredential, "email or password wrong")
	}

	if oldSessionID != "" {
		if err := s.sessionRepo.Delete(ctx, oldSessionID); err != nil {
			return nil, "", fmt.Errorf("delete session: %w", err)
		}
	}

	sessionID, err := auth.GenerateSecureToken()
	if err != nil {
		return nil, "", fmt.Errorf("generate token: %w", err)
	}

	csrfToken, err := auth.GenerateSecureToken()
	if err != nil {
		return nil, "", fmt.Errorf("generate token: %w", err)
	}

	const sessionDuration = 24 * time.Hour
	now := time.Now()

	session := &entity.Session{
		ID:        sessionID,
		UserID:    user.ID,
		CSRFToken: csrfToken,
		CreatedAt: now,
		ExpiresAt: now.Add(sessionDuration),
	}

	if err := s.sessionRepo.Create(ctx, session, sessionDuration); err != nil {
		return nil, "", fmt.Errorf("create session: %w", err)
	}

	s.Log.WithContext(ctx).Info("login success")

	response := &model.LoginResponse{
		ID:    user.ID,
		Email: user.Email,
	}

	return response, sessionID, nil
}

func (s *authUseCaseImpl) Logout(ctx context.Context, sessionID string) error {

	if sessionID == "" {
		return nil
	}

	if err := s.sessionRepo.Delete(ctx, sessionID); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	s.Log.WithContext(ctx).Info("logout success")

	return nil
}

func (s *authUseCaseImpl) Me(ctx context.Context, userID int32) (*model.UserResponse, error) {
	tx := s.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	user := new(entity.User)
	if err := s.UserRepo.FindById(tx, user, userID); err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	response := &model.UserResponse{
		ID:    user.ID,
		Email: user.Email,
	}

	return response, nil
}
