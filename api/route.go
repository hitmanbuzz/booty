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
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type apiRoute struct {
	logger      *slog.Logger
	chatHandler *chat.ChatHandler
	config      *internal.Config
	d           *db.DatabaseHandler
}

// `/ws` route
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

	conn.SetReadLimit(ar.config.Message.MaxSize)

	client := chat.Client{
		Id:   -1,
		Conn: conn,
	}

	err = client.SetUserId(gctx, ar.config)
	if err != nil {
		ar.logger.Error("error get userID", "error", err)
		gctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid session cookie",
		})
		return
	}

	if client.Id == -1 {
		ar.logger.Error("invalid userID", "userID", client.Id)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to connect to websocket due to internal server error",
		})
		return
	}

	ar.chatHandler.Subscribe(conn, &client)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for {
		message, err := client.Read(ctx, int(ar.config.Message.MaxLen))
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

			ar.chatHandler.Unsubscribe(&client)
			return
		}

		// TODO: store the message in database before broadcasting
		err = ar.chatHandler.Broadcast(ctx, client.Id, message)
		if err != nil {
			ar.logger.Error("error broadcasting message", "error", err)
			// TODO: remove failed clients
		}
	}
}

// `/register` route
func (ar *apiRoute) register(gctx *gin.Context) {
	username := gctx.PostForm("username")
	password := gctx.PostForm("password")

	valid := internal.HandleAuthInput(ar.config, username, password)
	if !valid {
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

	err = internal.SetUserCookie(gctx, userID, ar.config, ar.logger)
	if err != nil {
		ar.logger.Error("error saving cookie", "user_id", userID, "username", username, "error", err)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to set cookie due to internal server error",
		})
		return
	}

	ar.logger.Info("user created", "username", username, "user_id", userID)
	gctx.JSON(http.StatusOK, gin.H{
		"status": "register successful",
	})
}

// `/login` route
func (ar *apiRoute) login(gctx *gin.Context) {
	username := gctx.PostForm("username")
	password := gctx.PostForm("password")

	valid := internal.HandleAuthInput(ar.config, username, password)
	if !valid {
		ar.logger.Error("auth input length", "username length", len(username), "password length", len(password))
		gctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":    "username or password length requirement not met",
			"username": fmt.Sprintf("atleast %d and max %d", ar.config.Auth.MinUserLen, ar.config.Auth.MaxUserLen),
			"password": fmt.Sprintf("atleast %d and max %d", ar.config.Auth.MinPassLen, ar.config.Auth.MaxPassLen),
		})
		return
	}

	user, err := ar.d.GetUser(gctx.Request.Context(), username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			ar.logger.Error("user not found", "username", username)
			gctx.JSON(http.StatusNotFound, gin.H{
				"error": "wrong username or password",
			})
			return
		} else {
			ar.logger.Error("failed to get user", "username", username, "error", err)
			gctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to login due to internal server error",
			})
			return
		}
	}

	result := internal.ComparePass(password, user.Password)
	if !result {
		ar.logger.Error("wrong password", "username", username, "password", password)
		gctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "wrong username or password",
		})
		return
	}

	err = internal.SetUserCookie(gctx, user.Id, ar.config, ar.logger)
	if err != nil {
		ar.logger.Error("error saving cookie", "user_id", user.Id, "username", username, "error", err)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to set cookie due to internal server error",
		})
		return
	}

	ar.logger.Info("user logged in", "username", username)
	gctx.JSON(http.StatusOK, gin.H{
		"status": "login successful",
	})
}
