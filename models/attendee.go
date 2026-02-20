package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Attendee struct {
	UserID    string `gorm:"primaryKey;type:varchar(255)" json:"userId"`
	EventID   string `gorm:"primaryKey;type:varchar(255)" json:"eventId"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt   `gorm:"index"`
	Status    AttendanceStatus `json:"status" validate:"required"`
}

// BeforeCreate These functions are called before creating any Post
func (attendee *Attendee) BeforeCreate(_ *gorm.DB) (err error) {
	attendee.UserID = uuid.New().String()
	attendee.EventID = uuid.New().String()
	return
}
