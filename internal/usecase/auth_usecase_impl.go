package usecase

import (
	"context"
	"errors"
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
	tx := s.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := s.Validate.Struct(request); err != nil {
		s.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	var user entity.User
	err := s.UserRepo.FindByEmail(tx, &user, request.Email)

	if err == nil {
		s.Log.Warn("user with this email already exists")
		return nil, domain.NewError(domain.ErrorConflict, "email already used")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		s.Log.WithError(err).Error("error finding user by email")
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		s.Log.WithError(err).Error("error hashing password")
		return nil, err
	}

	user.Password = string(hashedPassword)
	user.Email = request.Email

	if err := s.UserRepo.Create(tx, &user); err != nil {
		s.Log.WithError(err).Error("error creating user")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		s.Log.WithError(err).Error("error creating user")
		return nil, err
	}

	return &model.RegisterUserResponse{
		ID:    user.ID,
		Email: user.Email,
	}, nil
}

func (s *authUseCaseImpl) Login(ctx context.Context, request *model.LoginRequest, oldSessionID string) (*model.LoginResponse, string, error) {
	tx := s.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := s.Validate.Struct(request); err != nil {
		s.Log.WithError(err).Warn("error validating request body")
		return nil, "", err
	}

	user := new(entity.User)
	if err := s.UserRepo.FindByEmail(tx, user, request.Email); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.Log.WithError(err).Warn("email not found")
			return nil, "", domain.NewError(domain.ErrorUnauthorized, "email or password wrong")
		}
		s.Log.WithError(err).Error("error finding user by email")
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		s.Log.WithError(err).Error("error comparing password")
		return nil, "", domain.NewError(domain.ErrInvalidCredential, "email or password wrong")
	}

	if oldSessionID != "" {
		if err := s.sessionRepo.Delete(ctx, oldSessionID); err != nil {
			s.Log.WithError(err).Error("error delete session")
		}
	}

	sessionID, err := auth.GenerateSecureToken()
	if err != nil {
		s.Log.WithError(err).Error("error generate session ID")
		return nil, "", err
	}

	csrfToken, err := auth.GenerateSecureToken()
	if err != nil {
		s.Log.WithError(err).Error("error generate csrf token")
		return nil, "", err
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
		s.Log.WithError(err).Error("error creating session")
		return nil, "", err
	}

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
		s.Log.WithError(err).Error("error delete session")
		return err
	}

	return nil
}

func (s *authUseCaseImpl) Me(ctx context.Context, userID int32) (*model.UserResponse, error) {
	tx := s.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	user := new(entity.User)
	if err := s.UserRepo.FindById(tx, user, userID); err != nil {
		s.Log.WithError(err).Error("error find user by id")
		return nil, err
	}

	response := &model.UserResponse{
		ID:    user.ID,
		Email: user.Email,
	}

	return response, nil
}
