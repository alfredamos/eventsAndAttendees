package controllers

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func ChangeUserPasswordController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the dto.ChangeUserPasswordRequest.
		request := dto.ChangeUserPasswordRequest{}

		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
			return errors.New(err.Error())
		}

		//----> Initialize the UserAuthRepo.
		userAuthRepo := repositories.UserAuthRepoImpl{DB: db}

		//----> Call the ChangeUserPassword method.
		if err := userAuthRepo.ChangeUserPassword(request); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON("Password changed successfully.")

	}
}

func ChangeUserRoleController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the dto.ChangeUserRoleRequest.
		request := dto.ChangeUserRoleRequest{}

		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
			return errors.New(err.Error())
		}

		//----> Initialize the UserAuthRepo.
		userAuthRepo := repositories.UserAuthRepoImpl{DB: db}

		//----> Call the ChangeUserRole method.
		user, err := userAuthRepo.ChangeUserRole(ctx, request)

		//----> Check for error.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON(user)

	}
}

func EditUserProfileController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the EditUserProfileRequest.
		request := dto.EditUserProfileRequest{}

		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
			return errors.New(err.Error())
		}

		//----> Initialize the UserAuthRepo.
		userAuthRepo := repositories.UserAuthRepoImpl{DB: db}

		//----> Call the EditProfile method.
		if err := userAuthRepo.EditUserProfile(request); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON("User profile has been edited successfully.")

	}
}

func GetCurrentUserController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the UserAuthRepo.
		userAuthRepo := repositories.UserAuthRepoImpl{DB: db}

		//----> Call the GetCurrentUser method.
		user, err := userAuthRepo.GetCurrentUser(ctx)

		//----> Check for error.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON(user)

	}
}

func LoginUserController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the LoginUserRequest.
		request := dto.LoginUserRequest{}

		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
			return errors.New(err.Error())
		}

		//----> Initialize the UserAuthRepo.
		userAuthRepo := repositories.UserAuthRepoImpl{DB: db}

		//----> Call the LoginUser method.
		session, err := userAuthRepo.LoginUser(ctx, request)

		//----> Check for error.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON(session)

	}
}

func LogoutUserController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the UserAuthRepo.
		userAuthRepo := repositories.UserAuthRepoImpl{DB: db}

		//----> Call the LogoutUser method.
		session, err := userAuthRepo.LogoutUser(ctx)

		//----> Check for error.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON(session)

	}
}

func RefreshUserTokenController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the UserAuthRepo.
		userAuthRepo := repositories.UserAuthRepoImpl{DB: db}

		//----> Call the RefreshUserToken method.
		session, err := userAuthRepo.RefreshUserUser(ctx)

		//----> Check for error.
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON(session)

	}
}

func SignupUserController(db *gorm.DB) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		//----> Initialize the dto.SignupUserRequest.
		request := dto.SignupUserRequest{}

		//----> Get the request payload.
		if err := ctx.BodyParser(&request); err != nil {
			return errors.New(err.Error())
		}

		//----> Initialize the UserAuthRepo.
		userAuthRepo := repositories.UserAuthRepoImpl{DB: db}

		//----> Call the SignupUser method.
		if err := userAuthRepo.SignupUser(request); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(err.Error())
		}

		//----> Return success response.
		return ctx.Status(fiber.StatusOK).JSON("User signup successfully.")

	}
}
