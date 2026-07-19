package services

import (
	"library-app/models"

	"library-app/repositories"
)

func GetBooks() (
	[]models.Book, error) {

	return repositories.GetBooks()

}

func CreateBook(
	book *models.Book,
) error {

	return repositories.CreateBook(book)

}

func GetBookByID(
	id string,
) (*models.Book, error) {

	return repositories.GetBookByID(id)

}

func UpdateBook(
	book *models.Book,
) error {

	return repositories.UpdateBook(book)

}

func DeleteBook(
	id string,
) error {

	return repositories.DeleteBook(id)

}
