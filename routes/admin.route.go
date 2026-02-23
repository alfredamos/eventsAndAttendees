package routes

import (
	"eventsAndAttendees/controllers"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func AdminRoutes(router fiber.Router, db *gorm.DB) {
	//----> Auth routes.
	router.Patch("/auth/change-role", controllers.ChangeUserRoleController(db))

	//----> Attendee routes.
	router.Get("/attendees/by-event-id/:eventId", controllers.GetAttendeeByEventIdController(db))
	router.Get("/attendees/by-status/:status", controllers.GetAttendeeByStatusController(db))
	router.Get("/attendees/by-user-id/:userId", controllers.GetAttendeeByUserIdController(db))

	//----> Event routes.
	router.Post("/events", controllers.CreateEventController(db))
	router.Get("/events/:id", controllers.GetEventByIdController(db))
	router.Delete("/events/:id", controllers.DeleteEventByIdController(db))
	router.Patch("/events/:id", controllers.EditEventByIdController(db))

	//----> Token routes.
	router.Delete("/tokens/all/delete-all", controllers.DeleteAllInvalidTokensController(db))

	//----> User routes.
	router.Delete("/users/:id", controllers.DeleteUserByIdController(db))
	router.Get("/users", controllers.GetAllUsersController(db))
}
