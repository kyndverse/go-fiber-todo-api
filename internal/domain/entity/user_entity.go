package entity

type User struct {
	ID       int32  `gorm:"column:id;primaryKey;autoIncrement"`
	Email    string `gorm:"column:email"`
	Password string `gorm:"column:password"`
	Todos    []Todo `gorm:"foreignKey:UserId;references:ID"`
}
