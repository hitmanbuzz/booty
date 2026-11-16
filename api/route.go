package api

import (
	"booty/chat"
	"booty/internal"
	"context"
	"fmt"
	"log/slog"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

type apiRoute struct {
	logger      *slog.Logger
	chatHandler *chat.ChatHandler
	config      internal.Config
}

func (ar apiRoute) websocket(gc *gin.Context) {
	conn, err := websocket.Accept(gc.Writer, gc.Request, nil)
	if err != nil {
		ar.logger.Error("error connecting to websocket route", "client", gc.Request.RemoteAddr, "error", err)
	}

	defer conn.Close(websocket.StatusInternalError, "websocket handler exit")

	ar.logger.Info("new websocket client", "client", gc.Request.RemoteAddr)
	conn.SetReadLimit(ar.config.Message.MaxSize)

	client := &chat.Client{
		Conn: conn,
	}

	ar.chatHandler.Subscribe(client)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for {
		message, err := client.Read(ctx, int(ar.config.Message.MaxLen))
		if err != nil {
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure ||
				websocket.CloseStatus(err) == websocket.StatusGoingAway {
				ar.logger.Info("client disconnected", "client", gc.Request.RemoteAddr)
			} else {
				ar.logger.Error("read error", "error", err)
			}
			return
		}

		switch msg := message.(type) {
		case chat.MessageText:
			ar.logger.Info("message received", "message", msg.Data)
			err = conn.Write(ctx, websocket.MessageText, []byte("server received message"))
			if err != nil {
				ar.logger.Error("failed to write to client", "error", err)
			}
		default:
			ar.logger.Error("unexpected message type", "type", fmt.Sprintf("%T", msg))
		}
	}
}
