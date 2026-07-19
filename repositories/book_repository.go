package repositories

import (
	"library-app/config"
	"library-app/models"
)

func GetBooks() ([]models.Book, error) {

	var books []models.Book

	err := config.DB.
		Preload("Category").
		Order("created_at DESC").
		Find(&books).
		Error

	return books, err

}

func CreateBook(
	book *models.Book,
) error {

	return config.DB.Create(book).Error

}

func GetBookByID(
	id string,
) (*models.Book, error) {

	var book models.Book

	err := config.DB.
		Preload("Category").
		Where("id = ?", id).
		First(&book).
		Error

	return &book, err

}

func UpdateBook(book *models.Book) error {

	return config.DB.
		Debug().
		Model(&models.Book{}).
		Where("id = ?", book.ID).
		Updates(map[string]interface{}{
			"category_id":  book.CategoryID,
			"isbn":         book.ISBN,
			"title":        book.Title,
			"author":       book.Author,
			"publisher":    book.Publisher,
			"year_publish": book.YearPublish,
			"stock":        book.Stock,
			"cover":        book.Cover,
			"description":  book.Description,
		}).Error
}

func DeleteBook(
	id string,
) error {

	return config.DB.
		Delete(
			&models.Book{},
			"id = ?",
			id,
		).
		Error

}
