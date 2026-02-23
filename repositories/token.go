package repositories

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/middleware"
	"eventsAndAttendees/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type TokenRepositoryInt interface {
	Create(token *models.Token) error
	DeleteInvalidTokensByUserId(userId string, ctx *fiber.Ctx) error
	DeleteAllInvalidTokens() error
	FindTokenByAccessToken(accessToken string) (models.Token, error)
	FindAllValidTokensByUserId(userId string) ([]models.Token, error)
	RevokeAllValidTokensByUserId(userId string) error
}

type TokenRepositoryImpl struct {
	DB *gorm.DB
}

func (tokenRepository *TokenRepositoryImpl) CreateToken(request *dto.TokenRequest) error {
	//----> Validate the request payload.
	if err := validateTokenRequest(request); err != nil {
		return errors.New(err.Error())
	}

	//----> Get token from request.
	token := fromTokenRequestToToken(request)

	//----> Save the new token in its database.
	if err := tokenRepository.DB.Create(&token).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Send back response.
	return nil
}

func (tokenRepository *TokenRepositoryImpl) DeleteInvalidTokensByUserId(userId string, ctx *fiber.Ctx) error {
	//----> Check for admin privilege.
	isAllowed, err := middleware.OwnerCheckOrAdminByUserId(ctx, userId)

	//----> Check for error.
	if err != nil {
		return errors.New(err.Error())
	}

	//----> Check for admin privilege or owner.
	if !isAllowed {
		return errors.New("you are not authorized to perform this action")
	}

	//----> Retrieve all invalid tokens.
	queryConditions := QueryConditions{UserID: userId, TokenStatus: models.Invalid}
	return deleteInvalidTokens(queryConditions, tokenRepository)
}

func (tokenRepository *TokenRepositoryImpl) DeleteAllInvalidTokens() error {
	//----> Retrieve all invalid tokens.
	queryConditions := QueryConditions{TokenStatus: models.Invalid}
	return deleteInvalidTokens(queryConditions, tokenRepository)
}

func (tokenRepository *TokenRepositoryImpl) FindTokenByAccessToken(accessToken string) (models.Token, error) {
	//----> Initialize token object.
	token := new(models.Token)

	//----> Retrieve one token object by access token.
	queryConditions := QueryConditions{accessToken: accessToken}
	if err := tokenRepository.DB.Where(&queryConditions).First(&token).Error; err != nil {
		return models.Token{}, errors.New(err.Error())
	}

	//----> Send back result.
	return *token, nil
}

func (tokenRepository *TokenRepositoryImpl) FindAllValidTokensByUserId(userId string) ([]models.Token, error) {
	//----> Retrieve all valid tokens.
	queryConditions := QueryConditions{UserID: userId, TokenStatus: models.Valid}
	tokens, err := findValidOrInvalidTokens(queryConditions, tokenRepository)

	//----> Check for error in retrieving valid tokens.
	if err != nil {
		return nil, err
	}

	//----> Send back results.
	return tokens, nil
}

func (tokenRepository *TokenRepositoryImpl) RevokeAllValidTokensByUserId(userId string) error {
	//----> Retrieve all valid tokens.
	tokens, err := tokenRepository.FindAllValidTokensByUserId(userId)

	//----> Check for errors in retrieving valid tokens.
	if err != nil {
		return errors.New(err.Error())
	}

	//----> Revoke all valid tokens
	if err := revokeValidTokens(tokens, tokenRepository); err != nil {
		return errors.New(err.Error())
	}

	//----> Send back result.
	return nil

}
