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
	"strconv"
	"strings"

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

	// NOTE: this is not needed since the websocket connection doesn't send message directly
	// conn.SetReadLimit(ar.config.Message.MaxSize)

	client := &chat.Client{
		Id:   -1,
		Conn: conn,
		Name: "",
	}

	err = client.SetUser(gctx, ar.config)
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = ar.chatHandler.Subscribe(ctx, conn, client)
	if err != nil {
		ar.logger.Error("failed to subscribe user", "error", err)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to subscribe user due to to internal server error",
		})
		return
	}

	for {
		_, _, err := conn.Read(ctx)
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
			err := ar.chatHandler.Unsubscribe(client)
			if err != nil {
				ar.logger.Error(
					"failed to unsubscribe user from redis",
					"userID", client.Id,
					"userName", client.Name,
				)
			}
			return
		}
	}
}

// `/send-msg` route
func (ar *apiRoute) message(gctx *gin.Context) {
	var body internal.RequestMsg

	err := gctx.ShouldBindJSON(&body)
	if err != nil {
		ar.logger.Error("invalid request body", "where", "send_msg", "error", err)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if body.TargetId < 0 || len(body.TargetType) == 0 {
		ar.logger.Error("invalid target id", "targetId", body.TargetId)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	senderName, senderID, err := internal.GetUserFromCookie(gctx, ar.config)
	if err != nil {
		ar.logger.Error("error getting user data from cookie", "error", err)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request data",
		})
		return
	}

	sender := internal.MsgUser{
		Id:   senderID,
		Name: senderName,
	}

	// NOTE: handle the target_type on `chat` handler part
	err = ar.chatHandler.Handle(gctx.Request.Context(), body, &sender)
	if err != nil {
		ar.logger.Error("error sending message", "error", err)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to send message due to internal server error",
		})
		return
	}

	ar.logger.Info("message request", "target_type", body.TargetType, "target_id", body.TargetId, "message_len", len(body.Message))
	gctx.JSON(http.StatusOK, gin.H{
		"status": "message sent",
		"target": body.TargetId,
		"type":   body.TargetType,
	})
}

func (ar *apiRoute) fetch_messages(gctx *gin.Context) {
	convIDParam := gctx.Query("conv_id")
	limitParam := gctx.DefaultQuery("limit", strconv.Itoa(ar.config.Database.MessageQueryLimit))
	cursorIDParam := gctx.Query("cursor_id")

	if convIDParam == "" {
		ar.logger.Error("message query has empty convID")
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "param conv_id is empty",
		})
		return
	}

	convID, err := strconv.ParseInt(convIDParam, 10, 64)
	if err != nil {
		ar.logger.Error("invalid message query convID type", "convID", convIDParam)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid convID type",
		})
		return
	}

	if convID <= 0 {
		ar.logger.Error("message query convID is less or equal to 0", "convID", convID)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid conv_id",
		})
		return
	}

	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		ar.logger.Error("invalid message query limit type", "limit", limitParam)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid limit type",
		})
		return
	}

	if limit <= 0 {
		ar.logger.Warn("message query limit less or equal to 0", "limit", limit)
		gctx.JSON(http.StatusOK, gin.H{
			"status": "no message due to less limit",
		})
		return
	} else if limit > ar.config.Database.MessageQueryLimit {
		ar.logger.Error("message query limit exceeded allowed max limit", "limit", limit)
		gctx.JSON(http.StatusOK, gin.H{
			"error": "message query limit exceeded",
		})
		return
	}

	var cursorID *int64 = nil
	if len(cursorIDParam) > 0 {
		cursor_id, err := strconv.ParseInt(cursorIDParam, 10, 64)
		if err != nil {
			ar.logger.Error("invalid message query cursorID type", "cursorID", cursorIDParam)
			gctx.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid cursor_id type",
			})
			return
		}
		cursorID = &cursor_id
	}

	// TODO: check if user is in the group
	messages, err := ar.d.FetchMessages(gctx.Request.Context(), convID, limit, cursorID)
	if err != nil {
		ar.logger.Error("error fetching messages",
			"convID", convID,
			"limit", limit,
			"cursorID", cursorID,
			"error", err,
		)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get messaged due to internal server error",
		})
		return
	}

	if messages == nil {
		messages = []internal.DbMessage{}
	}

	gctx.JSON(http.StatusOK, messages)
}

func (ar *apiRoute) create_group(gctx *gin.Context) {
	var body internal.RequestCreateGroup

	err := gctx.ShouldBindJSON(&body)
	if err != nil {
		ar.logger.Error("invalid request body", "where", "create_group", "error", err)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	ok, l := internal.HandleGroupInput(ar.config, body.GroupName)
	if !ok {
		ar.logger.Error("group name length not allowed",
			"group_name", body.GroupName,
			"len", l,
		)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "group name length not allowed",
			"min_len": ar.config.Group.MinLen,
			"max_len": ar.config.Group.MaxLen,
		})
		return
	}

	creatorName, creatorID, err := internal.GetUserFromCookie(gctx, ar.config)
	if err != nil {
		ar.logger.Error("error getting user data from cookie", "error", err)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request data",
		})
		return
	}

	groupID, err := ar.d.InsertGroup(gctx.Request.Context(), creatorID, body.GroupName)
	if err != nil {
		ar.logger.Error("failed to create group",
			"creatorID", creatorID,
			"creatorName", creatorName,
			"groupName", body.GroupName,
			"error", err,
		)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create group due to internal server error",
		})
		return
	}

	ar.logger.Info("group created",
		"creatorID", creatorID,
		"creatorName", creatorName,
		"groupID", groupID,
		"groupName", body.GroupName,
	)
	gctx.JSON(http.StatusOK, gin.H{
		"status":     "group created",
		"group_id":   groupID,
		"group_name": body.GroupName,
	})
}

func (ar *apiRoute) join_group(gctx *gin.Context) {
	var body internal.RequestJoinGroup

	err := gctx.ShouldBindJSON(&body)
	if err != nil {
		ar.logger.Error("invalid request body", "where", "join_group", "error", err)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if body.GroupId < 0 {
		ar.logger.Error("invalid group id", "groupID", body.GroupId)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid group id",
		})
		return
	}

	userName, userID, err := internal.GetUserFromCookie(gctx, ar.config)
	if err != nil {
		ar.logger.Error("error getting user data from cookie", "error", err)
		gctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request data",
		})
		return
	}

	groupName, joinedAt, err := ar.d.InsertUserToGroup(gctx.Request.Context(), userID, body.GroupId)
	if err != nil {
		ar.logger.Error("error joining group", "userID", userID, "userName", userName, "error", err)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to join group due to internal server error",
		})
		return
	}

	// TODO: add in the redis cache
	ar.logger.Info("user joined group",
		"userID", userID,
		"userName", userName,
		"groupID", body.GroupId,
		"groupName", groupName,
		"joinedAt", joinedAt,
	)
	gctx.JSON(http.StatusOK, gin.H{
		"status":     "success",
		"group_id":   body.GroupId,
		"group_name": groupName,
		"joined_at":  joinedAt,
	})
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
	if errors.Is(err, pgx.ErrNoRows) {
		ar.logger.Info("user already exist", "username", username)
		gctx.JSON(http.StatusConflict, gin.H{
			"error": "user already exist",
		})
		return
	}

	if err != nil {
		ar.logger.Error("failed to create user", "username", username, "error", err)
		gctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create user due to internal server error",
		})
		return
	}

	err = internal.SetUserCookie(gctx, userID, username, ar.config, ar.logger)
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

	user, err := ar.d.GetUserByName(gctx.Request.Context(), strings.TrimSpace(username))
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

	err = internal.SetUserCookie(gctx, user.UserId, username, ar.config, ar.logger)
	if err != nil {
		ar.logger.Error("error saving cookie", "user_id", user.UserId, "username", username, "error", err)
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
