package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Fullname  string    `gorm:"size:100;not null"`
	Username  string    `gorm:"size:50;unique;not null"`
	Password  string    `gorm:"not null"`
	Role      string    `gorm:"size:20;default:admin"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.ID = uuid.New()
	return nil
}
