package model

type TodoCreateRequest struct {
	Description string `validate:"required" json:"description"`
}
