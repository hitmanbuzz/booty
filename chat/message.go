package chat

import (
	"booty/internal"
	"context"
	"log/slog"

	"github.com/coder/websocket"
)

type MessageHandler struct {
	message internal.RequestMsg
	logger  *slog.Logger
	target  *Client
}

func NewMessageHandler(targetClient *Client, m internal.RequestMsg, logger *slog.Logger) *MessageHandler {
	return &MessageHandler{
		message: m,
		logger:  logger,
		target:  targetClient,
	}
}

// send msg to client
func (m *MessageHandler) SendMsg(pctx context.Context) error {
	err := m.target.Conn.Write(pctx, websocket.MessageText, []byte(m.message.Message))
	if err != nil {
		return err
	}

	return nil
}
