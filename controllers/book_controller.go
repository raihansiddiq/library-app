package controllers

import (
	"fmt"

	"net/http"

	"strconv"

	"library-app/models"

	"library-app/repositories"

	"library-app/services"

	"github.com/gin-contrib/sessions"

	"github.com/gin-gonic/gin"

	"github.com/google/uuid"
)

// =========================
// LIST BOOK
// =========================

func BookIndex(c *gin.Context) {

	books, err :=
		services.GetBooks()

	if err != nil {

		c.String(
			500,
			"Error",
		)

		return

	}

	session :=
		sessions.Default(c)

	c.HTML(
		http.StatusOK,
		"layouts/base.html",
		gin.H{

			"title": "Buku",

			"fullname": session.Get("fullname"),

			"books": books,

			"page": "book",
		},
	)

}

// =========================
// CREATE PAGE
// =========================

func BookCreatePage(c *gin.Context) {

	session :=
		sessions.Default(c)

	categories, err :=
		repositories.GetCategories()

	if err != nil {

		c.String(
			500,
			"Error",
		)

		return

	}

	c.HTML(
		200,
		"layouts/base.html",
		gin.H{

			"title": "Tambah Buku",

			"fullname": session.Get("fullname"),

			"categories": categories,

			"page": "book_create",
		},
	)

}

// =========================
// STORE BOOK
// =========================

func BookStore(c *gin.Context) {

	categoryID, err :=
		uuid.Parse(
			c.PostForm("category_id"),
		)

	if err != nil {

		c.String(
			400,
			"Kategori tidak valid",
		)

		return

	}

	// cek kategori ada

	_, err =
		repositories.FindCategoryByID(
			categoryID.String(),
		)

	if err != nil {

		c.String(
			400,
			"Kategori tidak ditemukan",
		)

		return

	}

	book := models.Book{

		CategoryID: categoryID,

		ISBN: c.PostForm("isbn"),

		Title: c.PostForm("title"),

		Author: c.PostForm("author"),

		Publisher: c.PostForm("publisher"),

		YearPublish: atoi(
			c.PostForm("year_publish"),
		),

		Stock: atoi(
			c.PostForm("stock"),
		),

		Description: c.PostForm("description"),
	}

	err =
		services.CreateBook(
			&book,
		)

	if err != nil {

		c.String(
			500,
			err.Error(),
		)

		return

	}

	c.Redirect(
		302,
		"/books",
	)

}

// =========================
// EDIT PAGE
// =========================

func BookEditPage(c *gin.Context) {

	id :=
		c.Param("id")

	book, err :=
		services.GetBookByID(id)

	if err != nil {

		c.String(
			404,
			"Buku tidak ditemukan",
		)

		return

	}

	categories, err :=
		repositories.GetCategories()

	if err != nil {

		c.String(
			500,
			"Error",
		)

		return

	}

	session :=
		sessions.Default(c)

	c.HTML(
		200,
		"layouts/base.html",
		gin.H{

			"title": "Edit Buku",

			"book": book,

			"categories": categories,

			"fullname": session.Get("fullname"),

			"page": "book_edit",
		},
	)

}

// =========================
// UPDATE BOOK
// =========================

func BookUpdate(c *gin.Context) {

	id :=
		c.Param("id")

	book, err :=
		services.GetBookByID(id)

	if err != nil {

		c.String(
			404,
			"Buku tidak ditemukan",
		)

		return

	}

	categoryID :=
		c.PostForm("category_id")

	fmt.Println(
		"CATEGORY ID UPDATE:",
		categoryID,
	)

	parsedCategoryID, err :=
		uuid.Parse(
			categoryID,
		)

	if err != nil {

		c.String(
			400,
			"Kategori tidak valid",
		)

		return

	}

	// validasi kategori

	_, err =
		repositories.FindCategoryByID(
			parsedCategoryID.String(),
		)

	if err != nil {

		c.String(
			400,
			"Kategori tidak ditemukan",
		)

		return

	}

	book.CategoryID =
		parsedCategoryID

	book.ISBN =
		c.PostForm("isbn")

	book.Title =
		c.PostForm("title")

	book.Author =
		c.PostForm("author")

	book.Publisher =
		c.PostForm("publisher")

	book.YearPublish =
		atoi(
			c.PostForm("year_publish"),
		)

	book.Stock =
		atoi(
			c.PostForm("stock"),
		)

	book.Description =
		c.PostForm("description")

	err =
		services.UpdateBook(
			book,
		)

	if err != nil {

		c.String(
			500,
			err.Error(),
		)

		return

	}

	c.Redirect(
		302,
		"/books",
	)

}

// =========================
// DELETE BOOK
// =========================

func BookDelete(c *gin.Context) {

	id :=
		c.Param("id")

	err :=
		services.DeleteBook(id)

	if err != nil {

		c.String(
			500,
			err.Error(),
		)

		return

	}

	c.Redirect(
		302,
		"/books",
	)

}

// =========================
// HELPER
// =========================

func atoi(value string) int {

	result, err :=
		strconv.Atoi(value)

	if err != nil {

		return 0

	}

	return result

}
