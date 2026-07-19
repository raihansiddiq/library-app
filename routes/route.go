package routes

import (
	"library-app/controllers"
	"library-app/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/login")
	})

	r.GET("/login", controllers.ShowLogin)

	r.POST("/login", controllers.Login)

	r.GET("/logout", controllers.Logout)

	auth := r.Group("/")

	auth.Use(middleware.AuthMiddleware())

	{
		auth.GET("/dashboard", controllers.Dashboard)
	}

	auth.GET(
		"/categories",
		controllers.CategoryIndex,
	)

	auth.GET(
		"/categories/create",
		controllers.CategoryCreatePage,
	)

	auth.POST(
		"/categories",
		controllers.CategoryStore,
	)

	auth.GET(
		"/categories/:id/edit",
		controllers.CategoryEditPage,
	)

	auth.POST(
		"/categories/:id/update",
		controllers.CategoryUpdate,
	)

	auth.POST(
		"/categories/:id/delete",
		controllers.CategoryDelete,
	)

	auth.GET(
		"/books",
		controllers.BookIndex,
	)

	auth.GET(
		"/books/create",
		controllers.BookCreatePage,
	)

	auth.POST(
		"/books",
		controllers.BookStore,
	)

	auth.GET(
		"/books/:id/edit",
		controllers.BookEditPage,
	)

	auth.POST(
		"/books/:id/update",
		controllers.BookUpdate,
	)

	auth.POST(
		"/books/:id/delete",
		controllers.BookDelete,
	)

}
