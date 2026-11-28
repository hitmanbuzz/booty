package internal

import (
	"fmt"
	"log/slog"
	"net/http"
	"unicode/utf8"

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

// returns (`bool`, `size`, `len`)
//
// `len` can have -1 value if the `size` check returns false early
func HandleMsgInput(cfg *Config, msg RequestMsg) (bool, int, int) {
	if len(msg.Message) > int(cfg.Message.MaxSize) || len(msg.Message) == 0 {
		return false, len(msg.Message), -1
	}

	// checking if length is 0 doesn't make sense since we already check its size
	// but fuck anyways and just put here in case it might need
	c := utf8.RuneCountInString(msg.Message)
	if c > int(cfg.Message.MaxLen) || c == 0 {
		return false, len(msg.Message), c
	}

	return true, len(msg.Message), c
}

// returns (`bool`, `len`)
func HandleGroupInput(cfg *Config, groupName string) (bool, int) {
	c := utf8.RuneCountInString(groupName)
	if c > cfg.Group.MaxLen || c < cfg.Group.MinLen {
		return false, c
	}
	return true, c
}

// this set the `cookie` as well the `session`
func SetUserCookie(gctx *gin.Context, userID int64, name string, cfg *Config, logger *slog.Logger) error {
	session := sessions.Default(gctx)
	session.Set(cfg.Cookie.UserIdKey, userID)
	session.Set(cfg.Cookie.UserNameKey, name)
	err := session.Save()
	if err != nil {
		return err
	}

	logger.Info("session cookie set", "user_id", userID)
	return nil
}

// returns (`userName`, `userID`, error)
func GetUserFromCookie(gctx *gin.Context, cfg *Config) (string, int64, error) {
	session := sessions.Default(gctx)
	userID := session.Get(cfg.Cookie.UserIdKey)
	userName := session.Get(cfg.Cookie.UserNameKey)

	if userID == nil {
		return "", -1, fmt.Errorf("userID is empty")
	}

	if userName == nil {
		return "", -1, fmt.Errorf("userName is empty")
	}

	// NOTE: do we care about the type conversion error handling ???
	return userName.(string), userID.(int64), nil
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
