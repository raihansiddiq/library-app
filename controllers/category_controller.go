package controllers

import (
	"net/http"

	"library-app/models"
	"library-app/services"
	"library-app/utils"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func CategoryIndex(c *gin.Context) {

	categories, err := services.GetCategories()

	if err != nil {

		c.String(
			500,
			"Error",
		)

		return
	}

	session := sessions.Default(c)

	flash, flashType :=
		utils.GetFlash(session)

	c.HTML(
		http.StatusOK,
		"layouts/base.html",
		gin.H{

			"title": "Kategori",

			"fullname": session.Get("fullname"),

			"categories": categories,

			"flash": flash,

			"flashType": flashType,

			"page": "category",
		},
	)

}

func CategoryCreatePage(c *gin.Context) {

	session := sessions.Default(c)

	c.HTML(
		http.StatusOK,
		"layouts/base.html",
		gin.H{

			"title": "Tambah Kategori",

			"fullname": session.Get("fullname"),

			"page": "category_create",
		},
	)

}

func CategoryStore(c *gin.Context) {

	category := models.Category{

		Name: c.PostForm("name"),

		Description: c.PostForm("description"),
	}

	err :=
		services.CreateCategory(&category)

	session :=
		sessions.Default(c)

	if err != nil {

		utils.SetFlash(
			session,
			"Gagal menambahkan kategori",
			"danger",
		)

	} else {

		utils.SetFlash(
			session,
			"Kategori berhasil ditambahkan",
			"success",
		)

	}

	c.Redirect(
		http.StatusFound,
		"/categories",
	)

}

func CategoryEditPage(c *gin.Context) {

	id :=
		c.Param("id")

	category, err :=
		services.GetCategoryByID(id)

	if err != nil {

		c.String(
			404,
			"Category not found",
		)

		return
	}

	session :=
		sessions.Default(c)

	c.HTML(
		200,
		"layouts/base.html",
		gin.H{

			"title": "Edit Kategori",

			"category": category,

			"fullname": session.Get("fullname"),

			"page": "category_edit",
		},
	)

}

func CategoryUpdate(c *gin.Context) {

	id :=
		c.Param("id")

	category, err :=
		services.GetCategoryByID(id)

	if err != nil {

		c.String(
			404,
			"Category not found",
		)

		return

	}

	category.Name =
		c.PostForm("name")

	category.Description =
		c.PostForm("description")

	err =
		services.UpdateCategory(category)

	session :=
		sessions.Default(c)

	if err != nil {

		utils.SetFlash(
			session,
			"Gagal update kategori",
			"danger",
		)

	} else {

		utils.SetFlash(
			session,
			"Kategori berhasil diperbarui",
			"success",
		)

	}

	c.Redirect(
		302,
		"/categories",
	)

}

func CategoryDelete(c *gin.Context) {

	id :=
		c.Param("id")

	err :=
		services.DeleteCategory(id)

	session :=
		sessions.Default(c)

	if err != nil {

		utils.SetFlash(
			session,
			"Gagal menghapus kategori",
			"danger",
		)

	} else {

		utils.SetFlash(
			session,
			"Kategori berhasil dihapus",
			"success",
		)

	}

	c.Redirect(
		302,
		"/categories",
	)

}
