package dto

import (
	"eventsAndAttendees/models"
	"time"
)

type AttendeeRequest struct {
	UserID  string                  `json:"userId"`
	EventID string                  `json:"eventId"`
	Status  models.AttendanceStatus `json:"status" default:"Attending"`
}

type AttendeeResponse struct {
	UserID      string `json:"userId"`
	EventID     string `json:"eventId"`
	Status      models.AttendanceStatus
	EventName   string    `json:"eventName"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	Date        time.Time `json:"date"`
	UserName    string    `json:"userName"`
	UserEmail   string    `json:"userEmail"`
	UserImage   string    `json:"userImage"`
	UserPhone   string    `json:"userPhone"`
	Gender      string    `json:"gender"`
}
