package models

import (
	"time"

	"gorm.io/gorm"
)

type Attendee struct {
	UserID    string `gorm:"primaryKey;type:varchar(255)" json:"userId"`
	EventID   string `gorm:"primaryKey;type:varchar(255)" json:"eventId"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt   `gorm:"index"`
	Status    AttendanceStatus `json:"status" validate:"required,oneof=Attending Cancelled Register" gorm:"default:'Attending'"`
}
