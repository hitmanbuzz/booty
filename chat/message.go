package chat

import (
	"booty/cache"
	"booty/db"
	"booty/internal"
	"context"
	"fmt"
	"log/slog"

	"github.com/coder/websocket"
)

type MessageHandler struct {
	message internal.RequestMsg
	logger  *slog.Logger
	sender  *internal.MsgUser
	target  *Client
	d       *db.DatabaseHandler
}

func NewMessageHandler(
	sender *internal.MsgUser,
	msg internal.RequestMsg,
	logger *slog.Logger,
	d *db.DatabaseHandler,
) *MessageHandler {
	return &MessageHandler{
		message: msg,
		logger:  logger,
		sender:  sender,
		d:       d,
	}
}

func (m *MessageHandler) HandleMsg(pctx context.Context, r *cache.RedisCache) error {
	m.logger.Info("message received", "message", m.message.Message)

	convID, err := m.handleTargetType(pctx)
	if err != nil {
		return err
	}

	msgID, createdAt, err := m.d.InsertMessage(pctx, convID, m.sender.Id, m.message.Message)
	if err != nil {
		return fmt.Errorf("failed to insert message: %v", err)
	}

	m.logger.Info(
		"message inserted",
		"target_type", m.message.TargetType,
		"target_id", m.message.TargetId,
		"message_id", msgID,
		"time", createdAt.String(),
	)

	// TODO: broadcast the message to all online users with same `convID`

	return nil
}

// returns (`convID`, `error`)
func (m *MessageHandler) handleTargetType(pctx context.Context) (int64, error) {
	switch m.message.TargetType {
	case "direct":
		return m.handle_direct_msg(pctx)
	case "group":
		return m.handle_group_msg(pctx)
	default:
		return -1, fmt.Errorf("invalid target_type: %s", m.message.TargetType)
	}
}

// returns (`convID`, `error`)
func (m *MessageHandler) handle_direct_msg(pctx context.Context) (int64, error) {
	exist, err := m.d.UserExist(pctx, m.sender.Id)
	if err != nil {
		return -1, err
	}

	if !exist {
		return -1, fmt.Errorf("sender user does not exist: %d", m.sender.Id)
	}

	exist, err = m.d.UserExist(pctx, m.message.TargetId)
	if err != nil {
		return -1, err
	}

	if !exist {
		return -1, fmt.Errorf("target user does not exist: %d", m.message.TargetId)
	}

	convID, err := m.d.QueryDirectMessage(pctx, m.sender.Id, m.message.TargetId)
	if err != nil {
		return -1, err
	}

	return convID, nil
}

// returns (`convID`, `error`)
func (m *MessageHandler) handle_group_msg(pctx context.Context) (int64, error) {
	// TODO: implement group messaging
	return -1, nil
}

// send msg to client
func (m *MessageHandler) SendMsg(pctx context.Context) error {
	err := m.target.Conn.Write(pctx, websocket.MessageText, []byte(m.message.Message))
	if err != nil {
		return err
	}

	return nil
}
