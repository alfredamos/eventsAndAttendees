package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Event struct {
	ID          string `gorm:"primaryKey;type:varchar(255)" json:"id"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	Name        string         `json:"name" validate:"required"`
	Description string         `json:"description" validate:"required"`
	Date        time.Time      `json:"date" validate:"required"`
	Location    string         `json:"location" validate:"required"`
	Users       []User         `gorm:"many2many:userEvents;"`
}

// BeforeCreate These functions are called before creating any Post
func (event *Event) BeforeCreate(_ *gorm.DB) (err error) {
	event.ID = uuid.New().String()
	return
}
