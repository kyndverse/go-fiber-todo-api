package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/IhsanJati/go-fiber-todo-api/internal/model"
	"github.com/IhsanJati/go-fiber-todo-api/internal/repository"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type authServiceImpl struct {
	UserRepo   repository.UserRepository
	Validate   *validator.Validate
	JwtSecret  string
	Expiration time.Duration
}

func NewAuthService(userRepo repository.UserRepository, validate *validator.Validate, jwtSecret string, expiration time.Duration) AuthService {
	return &authServiceImpl{
		UserRepo:   userRepo,
		Validate:   validate,
		JwtSecret:  jwtSecret,
		Expiration: expiration,
	}
}

func (s authServiceImpl) Register(ctx context.Context, request model.RegisterUserRequest) (model.RegisterUserResponse, error) {
	if err := s.Validate.Struct(request); err != nil {
		return model.RegisterUserResponse{}, err
	}

	user, err := s.UserRepo.FindByEmail(ctx, request.Email)

	if err == nil {
		return model.RegisterUserResponse{}, errors.New("user with this email already exists")
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return model.RegisterUserResponse{}, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.RegisterUserResponse{}, err
	}

	user.Password = string(hashedPassword)
	user.Email = request.Email

	user, err = s.UserRepo.Insert(ctx, user)
	if err != nil {
		return model.RegisterUserResponse{}, err
	}

	return model.RegisterUserResponse{
		ID:    user.ID,
		Email: user.Email,
	}, nil
}

func (s authServiceImpl) Login(ctx context.Context, request model.LoginRequest) (model.LoginResponse, error) {
	if err := s.Validate.Struct(request); err != nil {
		return model.LoginResponse{}, err
	}

	user, err := s.UserRepo.FindByEmail(ctx, request.Email)
	if err != nil {
		return model.LoginResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		return model.LoginResponse{}, errors.New("password or email incorrect")
	}

	claim := jwt.MapClaims{
		"id":  user.ID,
		"exp": time.Now().Add(s.Expiration * time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	tokenString, err := token.SignedString([]byte(s.JwtSecret))
	if err != nil {
		return model.LoginResponse{}, err
	}

	return model.LoginResponse{
		Token: tokenString,
	}, nil
}
