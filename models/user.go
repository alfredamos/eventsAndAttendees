package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        string `json:"id" gorm:"primaryKey;type:varchar(255)"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Name      string         `validate:"required" json:"name"`
	Password  string         `validate:"required" json:"password"`
	Phone     string         `validate:"required" json:"phone"`
	Email     string         `validate:"required,email" json:"email" gorm:"unique"`
	Role      Role           `validate:"required,oneof=Admin User" json:"role" gorm:"default:'User'"`
	Gender    Gender         `validate:"required,oneof=Male Female" json:"gender" gorm:"default:'Male'"`
	Image     string         `validate:"required" json:"image"`

	Events []Event `gorm:"many2many:attendees;"`
	Tokens []Token `json:"tokens" gorm:"foreignKey:UserID"`
}

// BeforeCreate These functions are called before creating any Post
func (user *User) BeforeCreate(_ *gorm.DB) (err error) {
	user.ID = uuid.New().String()
	return
}
