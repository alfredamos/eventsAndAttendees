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

	//----> Event routes.
	router.Get("/events", controllers.GetAllEventsController(db))
	router.Get("/events/:id", controllers.GetEventByIdController(db))

	//----> Token routes.
	router.Delete("/tokens/delete-by-user-id/:userId", controllers.DeleteInvalidTokensByUserIdController(db))

	//----> User routes.
	router.Get("/users/:id", controllers.GetUserByIdController(db))

}
