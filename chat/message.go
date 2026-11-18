package chat

import (
	"context"
	"log/slog"

	"github.com/coder/websocket"
)

type Message struct {
	Msg        string `json:"message"`
	TargetType string `json:"target_type"`
	TargetId   int64  `json:"target_id"`
}

type MessageHandler struct {
	message Message
	logger  *slog.Logger
	client  *Client
}

func NewMessageHandler(client *Client, m Message, logger *slog.Logger) *MessageHandler {
	return &MessageHandler{
		message: m,
		logger:  logger,
		client:  client,
	}
}

// send msg to client
func (m *MessageHandler) SendMsg(pctx context.Context) error {
	err := m.client.Conn.Write(pctx, websocket.MessageText, []byte(m.message.Msg))
	if err != nil {
		return err
	}

	return nil
}
