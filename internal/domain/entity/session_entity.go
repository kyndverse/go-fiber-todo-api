package entity

import "time"

type Session struct {
	ID        string    `gorm:"column:id;primaryKey"`
	UserID    int32     `gorm:"column:user_id"`
	CreatedAt time.Time `gorm:"column:created_at"`
	ExpiresAt time.Time `gorm:"column:expires_at"`
}
