package controllers

import (
	"net/http"

	"library-app/services"
	"library-app/utils"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func ShowLogin(c *gin.Context) {

	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login",
	})

}

func Login(c *gin.Context) {

	username := c.PostForm("username")
	password := c.PostForm("password")

	user, err := services.Login(username, password)

	if err != nil {

		c.HTML(http.StatusOK, "login.html", gin.H{
			"error": err.Error(),
		})

		return

	}

	session := sessions.Default(c)

	session.Set("user_id", user.ID.String())
	session.Set("fullname", user.Fullname)
	session.Set("username", user.Username)
	session.Set("role", user.Role)

	session.Save()

	c.Redirect(http.StatusFound, "/dashboard")

}

func Logout(c *gin.Context) {

	session :=
		sessions.Default(c)

	utils.SetFlash(
		session,
		"Berhasil logout",
		"success",
	)

	session.Clear()

	session.Save()

	c.Redirect(
		http.StatusFound,
		"/login",
	)

}
