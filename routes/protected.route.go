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

	////----> Customer routes.
	//router.Get("/customers/:id", controllers.GetCustomerByIdController)
	//
	////----> Ticket routes.
	//router.Get("/tickets/:id", controllers.GetTicketByIdController)
	//router.Get("/tickets/get-tickets-by-user-email/:email", controllers.GetTicketByUserEmailController)
	//router.Patch("/tickets/job-completed/:id", controllers.TicketJobCompletedController)
	//
	////----> Token routes.
	//router.Delete("/tokens/delete-by-user-id/:userId", controllers.DeletInvalidTokensByUserIdController)
	//
	////----> User routes.
	//router.Get("/users/:id", controllers.GetUserByIdController)
	//router.Get("/users/get-user-by-email/:email", controllers.GetUserByEmailController)

}
