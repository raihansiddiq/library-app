package models

import (
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Book struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	CategoryID uuid.UUID `gorm:"type:uuid;not null"`

	Category Category

	ISBN string `gorm:"size:50;unique;not null"`

	Title string `gorm:"size:200;not null"`

	Author string `gorm:"size:150;not null"`

	Publisher string

	YearPublish int

	Stock int

	Cover string

	Description string

	CreatedAt time.Time

	UpdatedAt time.Time

	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (b *Book) BeforeCreate(tx *gorm.DB) error {

	b.ID = uuid.New()

	return nil

}
