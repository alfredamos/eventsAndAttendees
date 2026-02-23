package repositories

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/models"
)

func fromAttendeeRequestToAttendee(request *dto.AttendeeRequest) *models.Attendee {
	return &models.Attendee{
		UserID:  request.UserID,
		EventID: request.EventID,
		Status:  request.Status,
	}
}

func getAttendeeInfo(attendee *models.Attendee, attendeeRepo *AttendeeRepositoryImpl) (*dto.AttendeeResponse, error) {
	//----> Initialise eventRepositoryImpl and userRepositoryImpl.
	eventRepositoryImpl := EventRepositoryImpl{DB: attendeeRepo.DB}
	userRepositoryImpl := UserRepositoryImpl{DB: attendeeRepo.DB}

	//----> Fetch event by id.
	event, err := eventRepositoryImpl.GetEventById(attendee.EventID)

	//----> Check for error in fetching the event.
	if err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Fetch user by id.
	user, err := userRepositoryImpl.GetUserById(attendee.UserID)

	//----> Check for error in fetching the user.
	if err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Get attendee details.
	return attendeeDetails(attendee, event, user), nil
}

func attendeeDetails(attendee *models.Attendee, event *dto.EventResponse, user *dto.UserResponse) *dto.AttendeeResponse {
	return &dto.AttendeeResponse{
		UserID:      attendee.UserID,
		EventID:     attendee.EventID,
		Status:      attendee.Status,
		EventName:   event.Name,
		Description: event.Description,
		Location:    event.Location,
		Date:        event.Date,
		UserName:    user.Name,
		UserEmail:   user.Email,
		UserImage:   user.Image,
		UserPhone:   user.Phone,
		Gender:      user.Gender,
	}
}

func detailsOfAttendee(attendee *models.Attendee, event *models.Event, user *models.User) dto.AttendeeResponse {
	return dto.AttendeeResponse{
		UserID:      attendee.UserID,
		EventID:     attendee.EventID,
		Status:      attendee.Status,
		EventName:   event.Name,
		Description: event.Description,
		Location:    event.Location,
		Date:        event.Date,
		UserName:    user.Name,
		UserEmail:   user.Email,
		UserImage:   user.Image,
		UserPhone:   user.Phone,
		Gender:      string(user.Gender),
	}
}

func attendeesInfo(attendees []*models.Attendee, events []*models.Event, users []*models.User) []dto.AttendeeResponse {

	//----> Initialize attendeeResponses slice.
	var attendeeResponses []dto.AttendeeResponse

	for _, attendee := range attendees {
		//----> Get event by id.
		event := GetEventByID(events, attendee.EventID)

		//----> Get user by id.
		user := GetUserByID(users, attendee.UserID)

		eventResponse := detailsOfAttendee(attendee, event, user)

		attendeeResponses = append(attendeeResponses, eventResponse)
	}

	return attendeeResponses
}

func GetUserByID(users []*models.User, id string) *models.User {
	for _, user := range users {
		if user.ID == id {
			return user
		}
	}
	//----> Return an empty User struct and false if not found
	return &models.User{}
}

func GetEventByID(events []*models.Event, id string) *models.Event {
	for _, event := range events {
		if event.ID == id {
			return event
		}
	}

	//----> Return an empty Event struct and false if not found
	return &models.Event{}
}

func getAttendeesInfoByEventId(event *models.Event, attendees []*models.Attendee, users []*models.User) []dto.AttendeeResponse {
	attendeeResponses := make([]dto.AttendeeResponse, 0)

	for _, attendee := range attendees {
		if attendee.EventID == event.ID {
			eventResponse := detailsOfAttendee(attendee, event, GetUserByID(users, attendee.UserID))
			attendeeResponses = append(attendeeResponses, eventResponse)
		}
	}

	return attendeeResponses
}

func getAttendeesInfoByUserId(user *models.User, attendees []*models.Attendee, events []*models.Event) []dto.AttendeeResponse {
	attendeeResponses := make([]dto.AttendeeResponse, 0)
	for _, attendee := range attendees {
		if attendee.UserID == user.ID {
			eventResponse := detailsOfAttendee(attendee, GetEventByID(events, attendee.EventID), user)
			attendeeResponses = append(attendeeResponses, eventResponse)
		}
	}
	return attendeeResponses
}
