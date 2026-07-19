package config

import (
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
)

func SessionStore() sessions.Store {

	secret := os.Getenv("SESSION_SECRET")

	if secret == "" {
		secret = "library-secret-key"
	}

	store := cookie.NewStore([]byte(secret))

	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
		Secure:   false, // ubah menjadi true saat production HTTPS
	})

	return store
}
