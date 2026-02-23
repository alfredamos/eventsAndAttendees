package routes

import (
	"eventsAndAttendees/controllers"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func ProtectedRoutes(router fiber.Router, db *gorm.DB) {
	//----> Auth routes.
	router.Patch("/auth/change-password", controllers.ChangeUserPasswordController(db))
	router.Patch("/auth/edit-profile", controllers.EditUserProfileController(db))
	router.Get("/auth/me", controllers.GetCurrentUserController(db))

	//----> Attendee routes.
	router.Post("/attendees", controllers.CreateAttendeeController(db))
	router.Delete("/events/:eventId/attendees/:userId", controllers.DeleteAttendeeController(db))
	router.Patch("/events/:eventId/attendees/:userId", controllers.EditAttendeeController(db))
	router.Get("/attendees", controllers.GetAllAttendeesController(db))
	router.Get("/events/:eventId/attendees/:userId", controllers.GetAttendeeByUserIdController(db))

	//----> Event routes.
	router.Get("/events", controllers.GetAllEventsController(db))
	router.Get("/events/:id", controllers.GetEventByIdController(db))

	//----> Token routes.
	router.Delete("/tokens/delete-by-user-id/:userId", controllers.DeleteInvalidTokensByUserIdController(db))

	//----> User routes.
	router.Get("/users/:id", controllers.GetUserByIdController(db))

}
