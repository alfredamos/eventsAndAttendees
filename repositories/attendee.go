package repositories

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/models"
	"fmt"

	"gorm.io/gorm"
)

type AttendeeRepositoryInt interface {
	CreateAttendee(request *dto.AttendeeRequest) error
	DeleteAttendee(eventId string, userId string) error
	EditAttendee(eventId string, userId string) error
	GetAllAttendees() ([]*dto.AttendeeResponse, error)
	GetAttendeesByEventId(eventId string) ([]*dto.AttendeeResponse, error)
	GetAttendeesByStatus(eventId string) ([]*dto.AttendeeResponse, error)
	GetAttendeesByUserId(userId string) (*dto.AttendeeResponse, error)
}

type AttendeeRepositoryImpl struct {
	DB *gorm.DB
}

func (attendeeRepository *AttendeeRepositoryImpl) CreateAttendee(request *dto.AttendeeRequest) (*dto.AttendeeResponse, error) {
	fmt.Printf("CreateAttendeeController, request: %v", request)
	//----> Validate request payload.
	if err := validateAttendeeRequest(request); err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Get attendee from request.
	attendee := fromAttendeeRequestToAttendee(request)

	//----> Create attendee.
	if err := attendeeRepository.DB.Create(&attendee).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Get attendee details
	attendeeDetails, err := getAttendeeInfo(attendee, attendeeRepository)

	//----> Check for error.
	if err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Send back response.
	return attendeeDetails, nil
}

func (attendeeRepository *AttendeeRepositoryImpl) DeleteAttendee(eventId, userId string) error {
	//----> Initialize attendee.
	attendee := new(models.Attendee)

	//----> Initialize both eventRepository and userRepository.
	eventRepository := EventRepositoryImpl{DB: attendeeRepository.DB}
	userRepository := UserRepositoryImpl{DB: attendeeRepository.DB}

	//----> Fetch event and user by id.
	_, err := eventRepository.GetEventById(eventId)

	//----> Check for error in fetching the event.
	if err != nil {
		return errors.New(err.Error())
	}

	_, err = userRepository.GetUserById(userId)

	//----> Check for error in fetching the user.
	if err != nil {
		return errors.New(err.Error())
	}

	//----> Delete attendee.
	if err := attendeeRepository.DB.Where("event_id = ? AND user_id = ?", eventId, userId).Unscoped().Delete(&attendee).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Send back response.
	return nil
}

func (attendeeRepository *AttendeeRepositoryImpl) EditAttendee(request *dto.AttendeeRequest) (*dto.AttendeeResponse, error) {
	//----> Initialize attendee.
	attendee := new(models.Attendee)

	//----> Initialize both eventRepository and userRepository.
	eventRepository := EventRepositoryImpl{DB: attendeeRepository.DB}
	userRepository := UserRepositoryImpl{DB: attendeeRepository.DB}

	//----> Fetch event by id.
	event, err := eventRepository.GetEventById(request.EventID)

	//----> Check for error in fetching the event.
	if err != nil {
		return &dto.AttendeeResponse{}, errors.New(err.Error())
	}

	//----> Fetch user by id.
	user, err := userRepository.GetUserById(request.UserID)

	//----> Check for error in fetching the user.
	if err != nil {
		return &dto.AttendeeResponse{}, errors.New(err.Error())
	}

	//----> Edit attendee.
	attendee.Status = request.Status
	attendee.EventID = event.ID
	attendee.UserID = user.ID
	if err := attendeeRepository.DB.Where("event_id = ? AND user_id = ?", request.EventID, request.UserID).Updates(&attendee).Error; err != nil {
		return &dto.AttendeeResponse{}, errors.New(err.Error())
	}

	//----> Get the attendee updated details
	attendeeDetails, err := getAttendeeInfo(attendee, attendeeRepository)

	//----> Check for error.
	if err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Send back response.
	return attendeeDetails, nil
}

func (attendeeRepository *AttendeeRepositoryImpl) GetAllAttendees() ([]dto.AttendeeResponse, error) {
	//----> Initialize attendees slice.
	var attendees []*models.Attendee

	//----> Initialize events slice.
	var events []*models.Event

	//----> Initialize users slice.
	var users []*models.User

	//----> Fetch all attendees.
	if err := attendeeRepository.DB.Find(&attendees).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Fetch all events.
	if err := attendeeRepository.DB.Find(&events).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Fetch all users.
	if err := attendeeRepository.DB.Find(&users).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Get all attendees details.
	allAttendeesInfo := attendeesInfo(attendees, events, users)

	//----> Send back response.
	return allAttendeesInfo, nil
}

func (attendeeRepository *AttendeeRepositoryImpl) GetAttendeesByEventId(eventId string) ([]dto.AttendeeResponse, error) {
	//----> Initialize events slice.
	event := new(models.Event)

	//----> Fetch event by id.
	eventRepository := EventRepositoryImpl{DB: attendeeRepository.DB}
	if err := eventRepository.DB.First(&event, "id = ?", eventId).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Initialize attendees slice.
	attendees := make([]*models.Attendee, 0)

	//----> Fetch attendees by event id.
	if err := attendeeRepository.DB.Where("event_id = ?", eventId).Find(&attendees).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Initialize users slice.
	users := make([]*models.User, 0)

	//----> Fetch all users.
	userRepository := UserRepositoryImpl{DB: attendeeRepository.DB}
	if err := userRepository.DB.Find(&users).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Get all attendees details.
	allAttendeesInfo := getAttendeesInfoByEventId(event, attendees, users)

	//----> Send back response.
	return allAttendeesInfo, nil
}

func (attendeeRepository *AttendeeRepositoryImpl) GetAttendeesByStatus(status models.AttendanceStatus) ([]dto.AttendeeResponse, error) {
	//----> Initialize attendees slice.
	attendees := make([]*models.Attendee, 0)

	//----> Initialize events slice.
	events := make([]*models.Event, 0)

	//----> Initialize users slice.
	users := make([]*models.User, 0)

	//----> Fetch all attendees by status.
	if err := attendeeRepository.DB.Where("status = ?", status).Find(&attendees).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Fetch all events.
	if err := attendeeRepository.DB.Find(&events).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Fetch all users.
	if err := attendeeRepository.DB.Find(&users).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Get all attendees details.
	allAttendeesInfo := attendeesInfo(attendees, events, users)

	//----> Send back response.
	return allAttendeesInfo, nil
}

func (attendeeRepository *AttendeeRepositoryImpl) GetAttendeesByUserId(userId string) ([]dto.AttendeeResponse, error) {
	//----> Initialize user.
	user := new(models.User)

	//----> Fetch user by id.
	userRepository := UserRepositoryImpl{DB: attendeeRepository.DB}
	if err := userRepository.DB.First(&user, "id = ?", userId).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Initialize attendees slice.
	attendees := make([]*models.Attendee, 0)

	//----> Fetch all attendees by user id.
	if err := attendeeRepository.DB.Where("user_id = ?", userId).Find(&attendees).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Initialize events slice.
	events := make([]*models.Event, 0)

	//----> Fetch all events.
	eventRepository := EventRepositoryImpl{DB: attendeeRepository.DB}
	if err := eventRepository.DB.Find(&events).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Get all attendees details.
	allAttendeesInfo := getAttendeesInfoByUserId(user, attendees, events)

	//----> Send back response.
	return allAttendeesInfo, nil
}
