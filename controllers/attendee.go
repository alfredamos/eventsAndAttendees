package controllers

import (
	"eventsAndAttendees/dto"
	"eventsAndAttendees/middleware"
	"eventsAndAttendees/models"
	"eventsAndAttendees/repositories"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func CreateAttendeeController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.AttendeeRepositoryImpl.
		attendeeRepository := repositories.AttendeeRepositoryImpl{DB: db}

		//----> Initialize attendee request.
		request := new(dto.AttendeeRequest)

		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
			return ctx.Status(http.StatusBadRequest).JSON(err.Error())
		}

		//----> Get the user id from context.
		session, err := middleware.GetSession(ctx)

		//----> Check for error in getting session.
		if err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(err.Error())
		}

		request.UserID = session.UserId

		//----> Create attendee.
		attendeeDetails, err := attendeeRepository.CreateAttendee(request)

		//----> Check for error in creating attendee.
		if err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(http.StatusCreated).JSON(attendeeDetails)
	}
}

func DeleteAttendeeController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.AttendeeRepositoryImpl.
		attendeeRepository := repositories.AttendeeRepositoryImpl{DB: db}

		//----> Get the event id from context.
		eventId := ctx.Params("eventId")

		//----> Get the user id from context.
		userId := ctx.Params("userId")

		//----> Delete attendee with the given event id and user id.
		if err := attendeeRepository.DeleteAttendee(eventId, userId); err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(http.StatusOK).JSON(fiber.Map{"message": "Attendee deleted successfully."})
	}
}

func EditAttendeeController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize request payload.
		request := new(dto.AttendeeRequest)

		//----> Initialize the repositories.AttendeeRepositoryImpl.
		attendeeRepository := repositories.AttendeeRepositoryImpl{DB: db}

		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
		}

		//----> Get the event id from context.
		eventId := ctx.Params("eventId")
		request.EventID = eventId

		//----> Get the user id from context.
		userId := ctx.Params("userId")
		request.UserID = userId

		//----> Delete attendee with the given event id and user id.
		attendeeResponse, err := attendeeRepository.EditAttendee(request)

		//----> Check for error in editing attendee.
		if err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(http.StatusOK).JSON(attendeeResponse)
	}
}

func GetAllAttendeesController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.AttendeeRepositoryImpl.
		attendeeRepository := repositories.AttendeeRepositoryImpl{DB: db}

		//----> Fetch all the attendees from the database.
		attendeesInfo, err := attendeeRepository.GetAllAttendees()

		//----> Check for error in fetching all attendees.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(http.StatusOK).JSON(attendeesInfo)
	}
}

func GetAttendeeByEventIdController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.AttendeeRepositoryImpl.
		attendeeRepository := repositories.AttendeeRepositoryImpl{DB: db}

		//----> Get the event id from params.
		eventId := ctx.Params("eventId")

		//----> Fetch the attendee with the given event id from the database.
		attendees, err := attendeeRepository.GetAttendeesByEventId(eventId)

		//----> Check for error in fetching attendees.
		if err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(http.StatusOK).JSON(attendees)
	}
}

func GetAttendeeByStatusController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.AttendeeRepositoryImpl.
		attendeeRepository := repositories.AttendeeRepositoryImpl{DB: db}

		//----> Get the status from params.
		status := ctx.Params("status")
		attendeeStatus := models.AttendanceStatus(status)

		//----> Fetch the attendee with the given status from the database.
		attendees, err := attendeeRepository.GetAttendeesByStatus(attendeeStatus)

		//----> Check for error in fetching attendees.
		if err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(http.StatusOK).JSON(attendees)
	}
}

func GetAttendeeByUserIdController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.AttendeeRepositoryImpl.
		attendeeRepository := repositories.AttendeeRepositoryImpl{DB: db}

		//----> Get the user id from params.
		userId := ctx.Params("userId")

		//----> Fetch the attendee with the given user id from the database.
		attendees, err := attendeeRepository.GetAttendeesByUserId(userId)

		//----> Check for error in fetching attendees.
		if err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(http.StatusOK).JSON(attendees)
	}
}
