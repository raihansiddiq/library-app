package services

import (
	"errors"
	"library-app/models"
	"library-app/repositories"
	"library-app/utils"
)

func Login(username, password string) (*models.User, error) {

	user, err := repositories.FindUserByUsername(username)

	if err != nil {
		return nil, errors.New("username atau password salah")
	}

	if !utils.CheckPassword(password, user.Password) {
		return nil, errors.New("username atau password salah")
	}

	return user, nil

}
