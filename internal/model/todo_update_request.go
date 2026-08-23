package model

type TodoUpdateRequest struct {
	Description string `validate:"required" json:"description"`
	IsCompleted bool   `validate:"required" json:"is_completed"`
}
