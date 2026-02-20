package routes

import (
	"eventsAndAttendees/controllers"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func AdminRoutes(router fiber.Router, db *gorm.DB) {
	//----> Auth routes.
	router.Patch("/auth/change-role", controllers.ChangeUserRoleController(db))

	////----> Token routes.
	//router.Delete("/tokens/all/delete-all", controllers.DeletAllInvalidTokensController)
	//
	////----> User routes.
	//router.Delete("/users/:id", controllers.DeleteUserByIdController)
	//router.Get("/users", controllers.GetAllUsersController)
}
