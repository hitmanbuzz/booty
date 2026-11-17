package internal

import (
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// `bcrypt` hashing
func HashPass(pass string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	return string(bytes), err
}

// compare password using `bcrypt` internal compare hash password
func ComparePass(pass, hashpass string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashpass), []byte(pass))
	if err == nil {
		return true
	}
	return false
}

// check the length of `username` & `password`
func HandleAuthInput(cfg *Config, username, password string) bool {
	if len(username) > cfg.Auth.MaxUserLen ||
		len(username) < cfg.Auth.MinUserLen {
		return false
	}

	if len(password) > cfg.Auth.MaxPassLen ||
		len(password) < cfg.Auth.MinPassLen {
		return false
	}

	return true
}

// this set the `cookie` as well the `session`
func SetUserCookie(gctx *gin.Context, userID int64, cfg *Config) {
	gctx.SetCookie(
		cfg.Cookie.UserIdKey,
		strconv.FormatInt(userID, 10),
		cfg.Cookie.Age,
		"/",
		cfg.Cookie.Domain,
		cfg.Cookie.Secure,
		true,
	)
	session := sessions.Default(gctx)
	session.Set(cfg.Cookie.UserIdKey, userID)
	session.Save()
}
