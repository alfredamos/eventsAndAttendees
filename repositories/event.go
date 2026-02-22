package repositories

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/models"

	"gorm.io/gorm"
)

type EventRepositoryInt interface {
	CreateEvent(request *dto.EventRequest) (models.Event, error)
	DeleteEventById(id string) error
	EditEventById(id string, request *dto.EventToUpdate) error
	GetAllEvents() ([]*dto.EventResponse, error)
	GetEventById(id string) (*dto.EventResponse, error)
}

type EventRepositoryImpl struct {
	DB *gorm.DB
}

func (eventRepository *EventRepositoryImpl) CreateEvent(request *dto.EventRequest) (*dto.EventResponse, error) {
	//----> Validate the request payload.
	if err := validateEventRequest(request); err != nil {
		return &dto.EventResponse{}, errors.New(err.Error())
	}

	//----> Get event from request.
	event := fromEventRequestToEvent(request)

	//----> Create event.
	if err := eventRepository.DB.Create(&event).Error; err != nil {
		return &dto.EventResponse{}, errors.New(err.Error())
	}

	//----> Send back response.
	return dto.ToEvent(event), nil
}

func (eventRepository *EventRepositoryImpl) DeleteEventById(id string) error {
	//----> Fetch event by id.
	event, err := getOneEvent(id, eventRepository)

	//----> Check for error in fetching the event.
	if err != nil {
		return errors.New(err.Error())
	}

	//----> Delete event.
	if err := eventRepository.DB.Where("id = ?", id).Unscoped().Delete(&event).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Send back response.
	return nil
}

func (eventRepository *EventRepositoryImpl) EditEventById(id string, request *dto.EventToUpdate) error {
	//----> Validate the request payload.
	if err := validateEventToUpdate(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Fetch event by id.
	_, err := getOneEvent(id, eventRepository)

	//----> Check for error in fetching the event.
	if err != nil {
		return errors.New(err.Error())
	}

	//----> Get event from request.
	event := fromEventToUpdateToEvent(request)

	//----> Edit event.
	if err := eventRepository.DB.Where("id = ?", id).Updates(&event).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Send back response.
	return nil
}

func (eventRepository *EventRepositoryImpl) GetAllEvents() ([]*dto.EventResponse, error) {
	//----> Fetch all events.
	var events []*models.Event
	if err := eventRepository.DB.Find(&events).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Send back response.
	return dto.ToEvents(events), nil
}

func (eventRepository *EventRepositoryImpl) GetEventById(id string) (*dto.EventResponse, error) {
	//----> Fetch event by id.
	event, err := getOneEvent(id, eventRepository)

	//----> Check for error in fetching the event.
	if err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Send back response.
	return dto.ToEvent(event), nil
}
