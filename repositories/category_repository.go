package repositories

import (
	"library-app/config"
	"library-app/models"
)

func GetCategories() ([]models.Category, error) {

	var categories []models.Category

	err := config.DB.
		Order("created_at DESC").
		Find(&categories).
		Error

	return categories, err

}

func CreateCategory(
	category *models.Category,
) error {

	return config.DB.Create(category).Error

}

func FindCategoryByID(
	id string,
) (*models.Category, error) {

	var category models.Category

	err := config.DB.
		Where("id = ?", id).
		First(&category).
		Error

	return &category, err

}

func UpdateCategory(
	category *models.Category,
) error {

	return config.DB.Save(category).Error

}

func DeleteCategoryByID(
	id string,
) error {

	return config.DB.
		Delete(
			&models.Category{},
			"id = ?",
			id,
		).
		Error

}
