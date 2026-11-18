package chat

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/coder/websocket"
)

type Message interface {
	message()
}

type MessageText struct {
	Data []byte
}

func (mt MessageText) message() {}

type MessageFile struct {
	Metadata os.FileInfo
	Data     []byte
}

func (mt MessageFile) message() {}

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
	switch msg := m.message.(type) {
	case MessageText:
		m.logger.Info("message received", "message", msg.Data)
		err := m.client.Conn.Write(pctx, websocket.MessageText, msg.Data)
		if err != nil {
			return err
		}
	default:
		m.logger.Warn("invalid message type", "userID", m.client.Id, "message", msg)
		return nil
	}

	return nil
}

func (m *MessageHandler) HandleMsg() {
	switch msg := m.message.(type) {
	case MessageText:
		m.logger.Info("message received", "message", msg.Data)
	default:
		m.logger.Error("unexpected message type", "type", fmt.Sprintf("%T", msg))
	}
}
