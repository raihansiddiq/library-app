package utils

import (
	"github.com/gin-contrib/sessions"
)

func SetFlash(
	session sessions.Session,
	message string,
	messageType string,
) {

	session.Set(
		"flash_message",
		message,
	)

	session.Set(
		"flash_type",
		messageType,
	)

	session.Save()

}

func GetFlash(
	session sessions.Session,
) (string, string) {

	message := session.Get(
		"flash_message",
	)

	messageType := session.Get(
		"flash_type",
	)

	session.Delete(
		"flash_message",
	)

	session.Delete(
		"flash_type",
	)

	session.Save()

	if message == nil {

		return "", ""

	}

	return message.(string),
		messageType.(string)

}
