package internal

import (
	"log/slog"
	"net/http"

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
func SetUserCookie(gctx *gin.Context, userID int64, cfg *Config, logger *slog.Logger) error {
	session := sessions.Default(gctx)
	session.Set(cfg.Cookie.UserIdKey, userID)
	err := session.Save()
	if err != nil {
		return err
	}

	logger.Info("session cookie set", "user_id", userID)
	return nil
}

func AuthMiddleware(cfg *Config) gin.HandlerFunc {
	return func(gctx *gin.Context) {
		s := sessions.Default(gctx)
		userId := s.Get(cfg.Cookie.UserIdKey)
		if userId == nil {
			gctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "not logged in",
			})
			return
		}

		if _, ok := userId.(int64); !ok {
			gctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid cookie value",
			})
			return
		}

		gctx.Next()
	}
}
