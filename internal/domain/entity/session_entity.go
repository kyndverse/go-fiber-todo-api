package entity

import "time"

type Session struct {
	ID        string    `json:"id"`
	UserID    int32     `json:"user_id"`
	CSRFToken string    `json:"csrf_token"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}
