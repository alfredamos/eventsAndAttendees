package controllers

import (
	"eventsAndAttendees/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func DeleteAllInvalidTokensController(DB *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the TokenRepositoryImpl.
		tokenRepository := repositories.TokenRepositoryImpl{DB: DB}

		//----> Delete all invalid tokens.
		if err := tokenRepository.DeleteAllInvalidTokens(); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON("All invalid tokens have been deleted successfully.")
	}
}

func DeleteInvalidTokensByUserIdController(DB *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Retrieve the user id from the request params.
		userId := ctx.Params("userId")

		//----> Initialize the TokenRepositoryImpl.
		tokenRepository := repositories.TokenRepositoryImpl{DB: DB}

		//----> Delete all invalid tokens.
		if err := tokenRepository.DeleteInvalidTokensByUserId(userId, ctx); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON("All invalid tokens associated with this user have been deleted successfully.")
	}
}
