package infrastructure

import "time"

type User struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	FirebaseUID string `gorm:"column:firebase_uid;uniqueIndex;not null"`
	Email       string `gorm:"column:email;not null"`
	Name        string `gorm:"column:name"`
	PhotoURL    string `gorm:"column:photo_url"`

	Currency string `gorm:"column:currency;not null;default:COP"`

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (User) TableName() string { return "users" }
