package repositories

import (
	"library-app/config"
	"library-app/models"
)

func FindUserByUsername(username string) (*models.User, error) {

	var user models.User

	err := config.DB.
		Where("username = ?", username).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}
