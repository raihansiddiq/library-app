package controllers

import (
	"library-app/utils"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func Dashboard(c *gin.Context) {

	session := sessions.Default(c)

	flashMessage,
		flashType :=
		utils.GetFlash(session)

	c.HTML(
		200,
		"layouts/base.html",
		gin.H{

			"title": "Dashboard",

			"fullname": session.Get("fullname"),

			"flash": flashMessage,

			"flashType": flashType,

			"page": "dashboard",
		},
	)

}
