package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/IhsanJati/go-fiber-todo-api/internal/domain"
	"github.com/IhsanJati/go-fiber-todo-api/internal/domain/entity"
	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type authUseCaseImpl struct {
	DB         *gorm.DB
	Log        *logrus.Logger
	UserRepo   repository.UserRepository
	Validate   *validator.Validate
	JwtSecret  string
	Expiration time.Duration
}

func NewAuthUseCase(db *gorm.DB, logger *logrus.Logger, userRepo repository.UserRepository, validate *validator.Validate, jwtSecret string, expiration time.Duration) AuthUseCase {
	return &authUseCaseImpl{
		DB:         db,
		Log:        logger,
		UserRepo:   userRepo,
		Validate:   validate,
		JwtSecret:  jwtSecret,
		Expiration: expiration,
	}
}

func (s authUseCaseImpl) Register(ctx context.Context, request *model.RegisterUserRequest) (*model.RegisterUserResponse, error) {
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

func (s authUseCaseImpl) Login(ctx context.Context, request *model.LoginRequest) (*model.LoginResponse, error) {
	tx := s.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := s.Validate.Struct(request); err != nil {
		s.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	var user entity.User
	if err := s.UserRepo.FindByEmail(tx, &user, request.Email); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.Log.WithError(err).Warn("email not found")
			return nil, domain.NewError(domain.ErrorUnauthorized, "email or password wrong")
		}

		s.Log.WithError(err).Error("error finding user by email")
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		s.Log.WithError(err).Error("error comparing password")
		return nil, domain.NewError(domain.ErrorUnauthorized, "email or password wrong")
	}

	claim := jwt.MapClaims{
		"id":  user.ID,
		"exp": time.Now().Add(s.Expiration * time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	tokenString, err := token.SignedString([]byte(s.JwtSecret))
	if err != nil {
		s.Log.WithError(err).Error("error signing JWT token")
		return nil, err
	}

	return &model.LoginResponse{
		Token: tokenString,
	}, nil
}
