package controllers

import (
	"eventsAndAttendees/dto"
	"eventsAndAttendees/repositories"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func CreateEventController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.EventRepositoryImpl.
		eventRepositoryImpl := repositories.EventRepositoryImpl{DB: db}

		request := new(dto.EventRequest)
		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
			return ctx.Status(http.StatusBadRequest).JSON(err.Error())
		}

		//----> Store the new event in the database.
		event, err := eventRepositoryImpl.CreateEvent(request)

		//----> Check for error.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(fiber.StatusCreated).JSON(event)
	}
}

func DeleteEventByIdController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.EventRepositoryImpl.
		eventRepositoryImpl := repositories.EventRepositoryImpl{DB: db}

		//----> Get the event id from the request params.
		eventId := ctx.Params("id")

		//----> Delete the event with the given if from the database.
		if err := eventRepositoryImpl.DeleteEventById(eventId); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Event deleted successfully."})
	}
}

func EditEventByIdController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.EventRepositoryImpl.
		eventRepositoryImpl := repositories.EventRepositoryImpl{DB: db}

		request := new(dto.EventToUpdate)
		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
			return ctx.Status(http.StatusBadRequest).JSON(err.Error())
		}

		//----> Get the event id from the request params.
		eventId := ctx.Params("id")

		//----> Updated the event with the given id in the database.
		if err := eventRepositoryImpl.EditEventById(eventId, request); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Event updated successfully."})
	}
}

func GetAllEventsController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.EventRepositoryImpl.
		eventRepositoryImpl := repositories.EventRepositoryImpl{DB: db}

		//----> Fetch all the events from the database.
		events, err := eventRepositoryImpl.GetAllEvents()

		//----> Check for error.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(fiber.StatusCreated).JSON(events)
	}
}

func GetEventByIdController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the repositories.EventRepositoryImpl.
		eventRepositoryImpl := repositories.EventRepositoryImpl{DB: db}

		//----> Get the event id from the request params.
		eventId := ctx.Params("id")

		//----> Fetch the event with the given id from the database.
		event, err := eventRepositoryImpl.GetEventById(eventId)

		//----> Check for error.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Send back response.
		return ctx.Status(fiber.StatusCreated).JSON(event)
	}
}
