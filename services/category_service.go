package services

import (
	"library-app/models"
	"library-app/repositories"
)

func GetCategories() (
	[]models.Category, error) {

	return repositories.GetCategories()

}

func CreateCategory(
	category *models.Category,
) error {

	return repositories.CreateCategory(category)

}

func GetCategoryByID(
	id string,
) (*models.Category, error) {

	return repositories.FindCategoryByID(id)

}

func UpdateCategory(
	category *models.Category,
) error {

	return repositories.UpdateCategory(category)

}

func DeleteCategory(
	id string,
) error {

	return repositories.DeleteCategoryByID(id)

}
