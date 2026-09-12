package entity

type Todo struct {
	Id          int32  `gorm:"column:id;primaryKey;autoIncrement"`
	Description string `gorm:"column:description"`
	IsCompleted bool   `gorm:"column:is_completed"`
	UserId      int32  `gorm:"column:user_id"`
	User        User   `gorm:"foreignKey:UserId;references:ID"`
}
