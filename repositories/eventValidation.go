package repositories

import (
	"errors"
	"eventsAndAttendees/dto"

	"github.com/go-playground/validator/v10"
)

func validateEventRequest(request *dto.EventRequest) error {
	//---> Validate the request payload.
	validate := validator.New()
	if err := validate.Struct(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Return error if any
	return nil
}

func validateEventToUpdate(request *dto.EventToUpdate) error {
	//---> Validate the request payload.
	validate := validator.New()
	if err := validate.Struct(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Return error if any
	return nil
}
