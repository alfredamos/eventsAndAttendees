package repositories

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/middleware"
	"eventsAndAttendees/models"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserAuthRepoInt interface {
	ChangePassword(request dto.ChangeUserPasswordRequest) error
	ChangeUserRole(ctx *fiber.Ctx, userId string) (*dto.UserResponse, error)
	EditUserProfile(request dto.EditUserProfileRequest) error
	GetCurrentUser(ctx *fiber.Ctx) (*dto.UserResponse, error)
	LoginUser(ctx *fiber.Ctx, request dto.LoginUserRequest) (string, error)
	LogoutUser(ctx *fiber.Ctx) error
	RefreshUserToken(ctx *fiber.Ctx) (string, error)
	signupUser(request dto.SignupUserRequest) error
}

type UserAuthRepoImpl struct {
	DB *gorm.DB
}

func (userAuthRepo *UserAuthRepoImpl) ChangeUserPassword(request dto.ChangeUserPasswordRequest) error {
	//----> Validate request payload.
	if err := validateChangePasswordRequest(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Check for matching password.
	if err := checkPasswordMatch(request.ConfirmPassword, request.NewPassword); err != nil {
		return errors.New(err.Error())
	}

	//----> Check for existing user.
	user := new(models.User)
	if err := userAuthRepo.DB.First(&user, "email = ?", request.Email).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Check for valid password.
	if err := checkValidPassword([]byte(user.Password), []byte(request.OldPassword)); err != nil {
		return errors.New(err.Error())
	}

	//----> Hash new password.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)

	//----> Check for error.
	if err != nil {
		return errors.New(err.Error())
	}

	//----> Update password in a database.
	user.Password = string(hashedPassword)

	if err := userAuthRepo.DB.Save(&user).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Return error if any.
	return nil
}

func (userAuthRepo *UserAuthRepoImpl) ChangeUserRole(ctx *fiber.Ctx, request dto.ChangeUserRoleRequest) (*dto.UserResponse, error) {
	//----> Validate the request payload.
	if err := validateChangeUserRoleRequest(request); err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Initialize user.
	user := new(models.User)

	//----> Get session.
	session, err := middleware.GetSession(ctx)

	//----> Check for error in getting session.
	if err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Check for admin privilege.
	if !session.IsAdmin {
		return nil, errors.New("you are not authorized to perform this action")
	}

	//----> Get user from database.
	if err := userAuthRepo.DB.First(&user, "email = ?", request.Email).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Change user role.
	role := changeUserRole(user, user.Role)

	//----> Update user role in database.
	if err := userAuthRepo.DB.Model(&user).Update("role", role).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Return user response.
	return dto.ToUser(user), nil
}

func (userAuthRepo *UserAuthRepoImpl) EditUserProfile(request dto.EditUserProfileRequest) error {
	//----> Validate the request payload.
	if err := validateEditUserProfileRequest(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Check for existing user.
	user := new(models.User)
	if err := userAuthRepo.DB.First(&user, "email = ?", request.Email).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Check for valid password.
	if err := checkValidPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		return errors.New(err.Error())
	}

	//----> Save the changes in the database.
	userToEdit := fromEditUserProfileToUser(&request, user)
	userToEdit.CreatedAt = user.CreatedAt

	//----> Save the changes in the database.
	userToEdit.ID = user.ID
	if err := userAuthRepo.DB.Save(userToEdit).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Send back the response.
	return nil

}

func (userAuthRepo *UserAuthRepoImpl) GetCurrentUser(ctx *fiber.Ctx) (*dto.UserResponse, error) {
	//----> Get session.
	session, err := middleware.GetSession(ctx)

	//----> Check for error in getting session.
	if err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Get user from database.
	user := new(models.User)
	if err := userAuthRepo.DB.First(&user, "email = ?", session.Email).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Return user.
	return dto.ToUser(user), nil
}

func (userAuthRepo *UserAuthRepoImpl) LoginUser(ctx *fiber.Ctx, request dto.LoginUserRequest) (middleware.Session, error) {
	//----> Initialize user.
	user := new(models.User)

	//----> Validate the request payload.
	if err := validateLoginUserRequest(request); err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Check for existing user.
	if err := userAuthRepo.DB.First(&user, "email = ?", request.Email).Error; err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Check for valid password.
	if err := checkValidPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Generate access and refresh tokens and cookies.
	tokenJwt := makeTokenJwt(user)
	session, err := generateTokensAndCookies(ctx, tokenJwt, userAuthRepo)

	//----> Check for error.
	if err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Return the user session.
	return session, nil
}

func (userAuthRepo *UserAuthRepoImpl) LogoutUser(ctx *fiber.Ctx) (middleware.Session, error) {
	//----> Initialize token repository.
	tokenRepository := TokenRepositoryImpl{DB: userAuthRepo.DB}

	//----> Get session.
	session, err := middleware.GetSession(ctx)

	//----> Check for error in getting session.
	if err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Revoke all valid tokens.
	if err := tokenRepository.RevokeAllValidTokensByUserId(session.UserId); err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Delete the access-token cookie.
	accessTokenParam := accessTokenParam()
	middleware.DeleteCookie(ctx, accessTokenParam.TokenName, accessTokenParam.TokenPath)

	//----> Delete the refresh-token cookie.
	refreshTokenParam := refreshTokenParam()
	middleware.DeleteCookie(ctx, refreshTokenParam.TokenName, refreshTokenParam.TokenPath)

	return initialUserSession(), nil

}

func (userAuthRepo *UserAuthRepoImpl) RefreshUserUser(ctx *fiber.Ctx) (middleware.Session, error) {
	//----> Get refresh token from cookie.
	refreshTokenParam := refreshTokenParam()
	refreshToken := middleware.GetCookie(ctx, refreshTokenParam.TokenName)

	//----> Validate token.
	tokenJwt, err := middleware.ValidateToken(refreshToken, ctx)

	//----> Check for error.
	if err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Generate access and refresh tokens and cookies.
	session, err := generateTokensAndCookies(ctx, tokenJwt, userAuthRepo)

	//----> Check for error.
	if err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Return the user session.
	return session, nil
}

func (userAuthRepo *UserAuthRepoImpl) SignupUser(request dto.SignupUserRequest) error {
	//----> Validate the request payload.
	if err := validateSignupUserRequest(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Check for matching password.
	if err := checkPasswordMatch(request.ConfirmPassword, request.Password); err != nil {
	}

	//----> Check for existing user.
	user := new(models.User)
	if err := userAuthRepo.DB.First(&user, "email = ?", request.Email).Error; err == nil {
		return errors.New("user already exists")
	}

	//----> Hash the password.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

	//----> Check for error.
	if err != nil {
		return errors.New(err.Error())
	}

	//----> Save the user in the database.
	request.Password = string(hashedPassword)
	userToCreate := fromSignupUserToUser(&request)
	if err := userAuthRepo.DB.Create(&userToCreate).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Send back the response.
	return nil
}
