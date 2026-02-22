package dto

import (
	"eventsAndAttendees/models"
	"time"
)

type EventRequest struct {
	Name        string    `json:"name" validate:"required"`
	Description string    `json:"description" validate:"required"`
	Date        time.Time `json:"date" validate:"required"`
	Location    string    `json:"location" validate:"required"`
}

type EventToUpdate struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	Location    string    `json:"location"`
}

type EventResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	Location    string    `json:"location"`
}

func ToEvent(event *models.Event) *EventResponse {
	return &EventResponse{
		ID:          event.ID,
		Name:        event.Name,
		Description: event.Description,
		Date:        event.Date,
		Location:    event.Location,
	}
}

func ToEvents(events []*models.Event) []*EventResponse {
	var eventResponses []*EventResponse
	for _, event := range events {
		eventResponses = append(eventResponses, ToEvent(event))
	}
	return eventResponses
}
