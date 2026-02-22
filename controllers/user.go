package controllers

import (
	"eventsAndAttendees/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func DeleteUserByIdController(DB *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Retrieve the user id from the request params.
		userId := ctx.Params("id")

		//----> Initialize the UserRepositoryImpl.
		userRepository := repositories.UserRepositoryImpl{DB: DB}

		//----> Delete the user by id.
		if err := userRepository.DeleteUserById(userId); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON("User has been deleted successfully.")
	}
}

func GetUserByIdController(DB *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Retrieve the user id from the request params.
		userId := ctx.Params("id")

		//----> Initialize the UserRepositoryImpl.
		userRepository := repositories.UserRepositoryImpl{DB: DB}

		//----> Get the user by id.
		user, err := userRepository.GetUserById(userId)

		//----> Check for error in fetching the user.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON(user)
	}
}
func GetAllUsersController(DB *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the UserRepositoryImpl.
		userRepository := repositories.UserRepositoryImpl{DB: DB}

		//----> Delete the user by id.
		users, err := userRepository.GetAllUsers()

		//----> Check for error in fetching the users.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON(users)
	}
}
