package routes

import (
	"eventsAndAttendees/controllers"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func PublicRoutes(router fiber.Router, db *gorm.DB) {
	//----> Login user route.
	router.Post("/login", controllers.LoginUserController(db))
	router.Post("/logout", controllers.LogoutUserController(db))

	//----> Refresh user token route.
	router.Post("/refresh", controllers.RefreshUserTokenController(db))

	//----> Signup user route.
	router.Post("/signup", controllers.SignupUserController(db))
}
