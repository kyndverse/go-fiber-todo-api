package model

type TodoResponse struct {
	Id          int32  `json:"id"`
	Description string `json:"description"`
	IsCompleted bool   `json:"isCompleted"`
}

type CreateTodoRequest struct {
	Description string `validate:"required" json:"description"`
}

type UpdateTodoRequest struct {
	ID          int32  `validate:"required" json:"id"`
	Description string `validate:"required" json:"description"`
	IsCompleted bool   `json:"isCompleted"`
}

type SearchTodoRequest struct {
	UserID int32 `json:"user_id" validate:"min=1"`
	Page   int   `json:"page" validate:"min=1"`
	Size   int   `json:"size" validate:"min=1,max=100"`
}

type GetTodoRequest struct {
	ID int32 `json:"-" validate:"required"`
}

type DeleteTodoRequest struct {
	ID int32 `json:"-" validate:"required"`
}
