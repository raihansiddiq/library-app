package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Member struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	MemberCode string `gorm:"size:20;unique;not null"`

	Fullname string `gorm:"size:150;not null"`

	Email string `gorm:"size:150;unique"`

	Phone string `gorm:"size:20"`

	Address string `gorm:"type:text"`

	Status bool `gorm:"default:true"`

	CreatedAt time.Time

	UpdatedAt time.Time

	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (m *Member) BeforeCreate(tx *gorm.DB) error {

	m.ID = uuid.New()

	return nil
}
