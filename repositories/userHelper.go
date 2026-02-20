package repositories

import (
	"errors"
	"eventsAndAttendees/models"
)

func getOneUser(id string, userRepository UserRepositoryImpl) (*models.User, error) {
	//----> Initialize user object.
	user := new(models.User)

	//----> Fetch user by id.
	if err := userRepository.DB.First(&user, "id = ?", id).Error; err != nil {
		return &models.User{}, errors.New(err.Error())
	}

	//----> Return user response.
	return user, nil

}
