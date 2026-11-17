package api

import (
	"booty/chat"
	"booty/db"
	"booty/internal"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/coder/websocket"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type apiRoute struct {
	logger      *slog.Logger
	chatHandler *chat.ChatHandler
	config      *internal.Config
	d           *db.DatabaseHandler
}

func (ar *apiRoute) websocket(gctx *gin.Context) {
	conn, err := websocket.Accept(gctx.Writer, gctx.Request, nil)
	if err != nil {
		ar.logger.Error(
			"error connecting to websocket route",
			"client", gctx.Request.RemoteAddr,
			"error", err,
		)
	}

	defer conn.Close(websocket.StatusInternalError, "websocket handler exit")

	ar.logger.Info(
		"new websocket client",
		"client", gctx.Request.RemoteAddr,
	)

	conn.SetReadLimit(ar.config.Message.MaxSize)

	c := ar.chatHandler.Subscribe(conn, 1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for {
		message, err := c.Read(ctx, int(ar.config.Message.MaxLen))
		if err != nil {
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure ||
				websocket.CloseStatus(err) == websocket.StatusGoingAway {
				ar.logger.Info(
					"client disconnected",
					"client", gctx.Request.RemoteAddr,
				)
			} else {
				ar.logger.Error(
					"read error",
					"error", err,
				)
			}
			return
		}

		msgHandler := chat.NewMessage(message, ar.logger)
		msgHandler.HandleMsg()
	}
}

// use it on `/register` route
func (ar *apiRoute) register(gctx *gin.Context) {
	username := gctx.PostForm("username")
	password := gctx.PostForm("password")

	result := internal.HandleAuthInput(ar.config, username, password)
	if !result {
		ar.logger.Error("auth input length", "username length", len(username), "password length", len(password))
		gctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":    "username or password length requirement not met",
			"username": fmt.Sprintf("atleast %d and max %d", ar.config.Auth.MinUserLen, ar.config.Auth.MaxUserLen),
			"password": fmt.Sprintf("atleast %d and max %d", ar.config.Auth.MinPassLen, ar.config.Auth.MaxPassLen),
		})
		return
	}

	hashPass, err := internal.HashPass(password)
	if err != nil {
		ar.logger.Error("error hashing password", "error", err)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to register due to internal server error",
		})
		return
	}

	userID, err := ar.d.InsertUser(gctx.Request.Context(), username, hashPass)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			ar.logger.Info("user already exist", "username", username)
			gctx.JSON(http.StatusConflict, gin.H{
				"error": "user already exist",
			})
			return
		} else {
			ar.logger.Error("failed to create user", "username", username, "error", err)
			gctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to create user due to internal server error",
			})
			return
		}
	}

	internal.SetUserCookie(gctx, userID, ar.config)
	ar.logger.Info("user created", "username", username, "user_id", userID)
	gctx.JSON(http.StatusOK, gin.H{
		"status": "user created",
	})
}

func (ar *apiRoute) auth(gctx *gin.Context) {
	s := sessions.Default(gctx)
	userId := s.Get("userID")
	if userId == nil {
		gctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "not logged in",
		})
		return
	}

	gctx.Next()
}
