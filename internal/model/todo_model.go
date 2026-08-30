package model

type TodoCreateRequest struct {
	Description string `validate:"required" json:"description"`
}

type TodoUpdateRequest struct {
	Description string `validate:"required" json:"description"`
	IsCompleted bool   `validate:"required" json:"is_completed"`
}

type TodoResponse struct {
	Id          int    `json:"id"`
	Description string `json:"description"`
	IsCompleted bool   `json:"is_completed"`
}

type TodoFindRequest struct {
	Page int `json:"page" validate:"min=1"`
	Size int `json:"size" validate:"min=1,max=100"`
}
