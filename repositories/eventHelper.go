package repositories

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/models"
)

func getOneEvent(id string, eventRepository *EventRepositoryImpl) (*models.Event, error) {
	//----> Initialize event object.
	event := new(models.Event)

	//----> Fetch event by id.
	if err := eventRepository.DB.First(&event, "id = ?", id).Error; err != nil {
		return &models.Event{}, errors.New(err.Error())
	}

	//----> Return event response.
	return event, nil

}

func fromEventRequestToEvent(request *dto.EventRequest) *models.Event {
	return &models.Event{
		Name:        request.Name,
		Description: request.Description,
		Date:        request.Date,
		Location:    request.Location,
	}
}

func fromEventToUpdateToEvent(request *dto.EventToUpdate) *models.Event {
	return &models.Event{
		ID:          request.ID,
		Name:        request.Name,
		Description: request.Description,
		Date:        request.Date,
		Location:    request.Location,
	}
}
