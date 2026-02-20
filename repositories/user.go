package repositories

import (
	"errors"
	"eventsAndAttendees/dto"
	"eventsAndAttendees/models"

	"gorm.io/gorm"
)

type UserRepositoryInt interface {
	DeleteUser(id string) error
	GetAllUsers() (*[]dto.UserResponse, error)
	GetUserById(id string) (*dto.UserResponse, error)
}

type UserRepositoryImpl struct {
	DB *gorm.DB
}

func (userRepository *UserRepositoryImpl) DeleteUserById(id string) error {
	//----> Initialize user object.
	user := new(models.User)

	//----> Fetch user by id.
	_, err := getOneUser(id, *userRepository)

	//----> Check for error in fetching the user.
	if err != nil {
		return err
	}

	//----> Delete user.
	if err := userRepository.DB.Unscoped().Delete(&user).Error; err != nil {
		return errors.New(err.Error())
	}

	//----> Send back response.
	return nil
}

func (userRepository *UserRepositoryImpl) GetAllUsers() ([]*dto.UserResponse, error) {
	//----> Fetch all users.
	var users []*models.User
	if err := userRepository.DB.Find(&users).Error; err != nil {
		return nil, errors.New(err.Error())
	}

	//----> Send back users.
	return dto.ToUsers(users), nil
}

func (userRepository *UserRepositoryImpl) GetUserById(id string) (*dto.UserResponse, error) {
	//----> Fetch user by id.
	user, err := getOneUser(id, *userRepository)

	//----> Check for error in fetching the user.
	if err != nil {
		return &dto.UserResponse{}, errors.New(err.Error())
	}
	//----> Send back users.
	return dto.ToUser(user), nil
}
