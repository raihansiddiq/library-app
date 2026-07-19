package main

import (
	"os"

	"library-app/config"
	"library-app/routes"
	"library-app/utils"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	r := gin.Default()

	r.Static("/static", "./static")

	r.Static("/uploads", "./uploads")

	r.SetFuncMap(utils.TemplateFunctions())

	r.LoadHTMLGlob("templates/**/*.html")

	r.Use(
		sessions.Sessions(
			"library-session",
			config.SessionStore(),
		),
	)

	routes.SetupRoutes(r)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
