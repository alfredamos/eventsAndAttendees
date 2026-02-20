package repositories

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/middleware"
	"eventsAndAttendees/models"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func validateChangePasswordRequest(request dto.ChangeUserPasswordRequest) error {
	//---> Validate the request payload.
	validate := validator.New()
	if err := validate.Struct(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Return error if any
	return nil
}

func validateChangeUserRoleRequest(request dto.ChangeUserRoleRequest) error {
	//---> Validate the request payload.
	validate := validator.New()
	if err := validate.Struct(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Return error if any
	return nil
}

func validateEditUserProfileRequest(request dto.EditUserProfileRequest) error {
	//---> Validate the request payload.
	validate := validator.New()
	if err := validate.Struct(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Return error if any
	return nil
}
func validateLoginUserRequest(request dto.LoginUserRequest) error {
	//---> Validate the request payload.
	validate := validator.New()
	if err := validate.Struct(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Return error if any
	return nil
}

func validateSignupUserRequest(request dto.SignupUserRequest) error {
	//---> Validate the request payload.
	validate := validator.New()
	if err := validate.Struct(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Return error if any
	return nil
}

func checkPasswordMatch(oldPassword, newPassword string) error {
	if oldPassword != newPassword {
		return errors.New("passwords do not match")
	}

	//----> No error
	return nil
}

func checkValidPassword(encodedPassword []byte, rawPassword []byte) error {
	//----> Compare the password with the hashed password
	if err := bcrypt.CompareHashAndPassword(encodedPassword, rawPassword); err != nil {
		return errors.New("invalid password")
	}

	//----> No error
	return nil
}

func fromEditUserProfileToUser(editUserProfile *dto.EditUserProfileRequest, user *models.User) *models.User {
	return &models.User{
		Name:     editUserProfile.Name,
		Email:    user.Email,
		Phone:    editUserProfile.Phone,
		Gender:   editUserProfile.Gender,
		Image:    editUserProfile.Image,
		Role:     user.Role,
		Password: user.Password,
	}
}

func fromSignupUserToUser(signupUser *dto.SignupUserRequest) *models.User {
	return &models.User{
		Name:     signupUser.Name,
		Email:    signupUser.Email,
		Phone:    signupUser.Phone,
		Gender:   signupUser.Gender,
		Image:    signupUser.Image,
		Password: signupUser.Password,
		Role:     models.UserRole,
	}
}

func generateTokensAndCookies(ctx *fiber.Ctx, tokenJwt middleware.TokenJwt, userAuthRepo *UserAuthRepoImpl) (middleware.Session, error) {
	//----> Initialize token repository and token object.
	tokenRepository := TokenRepositoryImpl{DB: userAuthRepo.DB}
	token := models.Token{}
	token.UserID = tokenJwt.UserId

	//----> Revoked valid tokens.
	if err := tokenRepository.RevokeAllValidTokensByUserId(tokenJwt.UserId); err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Generate access-token and store it in a cookie.
	accessToken, err := middleware.GenerateAccessToken(tokenJwt.Name, tokenJwt.Email, tokenJwt.UserId, tokenJwt.Role)
	if err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Store the access-token in the cookie.
	token.AccessToken = accessToken
	accessTokenParam := accessTokenParam()
	middleware.SetCookie(ctx, accessTokenParam.TokenPath, accessTokenParam.TokenName, accessToken, accessTokenParam.TokenExpiresIn)

	//----> Generate refresh-token and store it in a cookie.
	refreshToken, err := middleware.GenerateRefreshToken(tokenJwt.Name, tokenJwt.Email, tokenJwt.UserId, tokenJwt.Role)
	if err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Store the refresh-token in the cookie.
	token.RefreshToken = refreshToken
	refreshTokenParam := refreshTokenParam()
	middleware.SetCookie(ctx, refreshTokenParam.TokenPath, refreshTokenParam.TokenName, refreshToken, refreshTokenParam.TokenExpiresIn)

	//-----> Make a token object and store it in the token db.
	tokenObject := MakeNewToken(&token)
	if err := tokenRepository.CreateToken(&tokenObject); err != nil {
		return middleware.Session{}, errors.New(err.Error())
	}

	//----> Return the user session.
	return makeSession(tokenJwt, accessToken), nil

}

func makeSession(tokenJwt middleware.TokenJwt, accessToken string) middleware.Session {
	return middleware.Session{
		Email:       tokenJwt.Email,
		Name:        tokenJwt.Name,
		IsLoggedIn:  true,
		UserId:      tokenJwt.UserId,
		Role:        tokenJwt.Role,
		AccessToken: accessToken,
		IsAdmin:     tokenJwt.Role == string(models.AdminRole),
	}
}

func makeTokenJwt(user *models.User) middleware.TokenJwt {
	return middleware.TokenJwt{
		Email:  user.Email,
		Name:   user.Name,
		Role:   string(user.Role),
		UserId: user.ID,
	}
}

func accessTokenParam() TokenParam {
	accessTokenPath := "/"
	accessTokenName := "accessToken"
	accessTokenExpiresIn := time.Now().Add(1 * time.Hour)

	return TokenParam{TokenName: accessTokenName, TokenPath: accessTokenPath, TokenExpiresIn: accessTokenExpiresIn}
}

func refreshTokenParam() TokenParam {
	refreshTokenPath := "/api/auth/refresh"
	refreshTokenName := "refreshToken"
	refreshTokenExpiresIn := time.Now().Add(7 * 24 * time.Hour)

	return TokenParam{TokenName: refreshTokenName, TokenPath: refreshTokenPath, TokenExpiresIn: refreshTokenExpiresIn}
}

func initialUserSession() middleware.Session {
	return middleware.Session{
		UserId:      "",
		Name:        "",
		Email:       "",
		Role:        "",
		IsAdmin:     false,
		IsLoggedIn:  false,
		AccessToken: "",
	}
}

func changeUserRole(user *models.User, role models.Role) models.Role {
	user.Role = role
	if role == models.AdminRole {
		return models.UserRole
	}

	return models.AdminRole
}
