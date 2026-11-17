package chat

import (
	"fmt"
	"log/slog"
	"os"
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
}

func NewMessage(m Message, logger *slog.Logger) *MessageHandler {
	return &MessageHandler{
		message: m,
		logger:  logger,
	}
}

func (m *MessageHandler) HandleMsg() {
	switch msg := m.message.(type) {
	case MessageText:
		m.logger.Info("message received", "message", msg.Data)
	default:
		m.logger.Error("unexpected message type", "type", fmt.Sprintf("%T", msg))
	}
}
