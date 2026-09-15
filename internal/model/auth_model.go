package model

type RegisterUserRequest struct {
	Email    string `validate:"required,email" json:"email"`
	Password string `validate:"required,min=8" json:"password"`
}

type RegisterUserResponse struct {
	ID    int32  `json:"id"`
	Email string `json:"email"`
}

type LoginRequest struct {
	Email    string `validate:"required,email" json:"email"`
	Password string `validate:"required,min=8" json:"password"`
}

type LoginResponse struct {
	ID    int32  `json:"id"`
	Email string `json:"email"`
}

type CSRFResponse struct {
	Csrf_token string `json:"csrf_token"`
}
