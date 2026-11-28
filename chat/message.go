package chat

import (
	"booty/cache"
	"booty/db"
	"booty/internal"
	"context"
	"fmt"
	"log/slog"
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

func (m *MessageHandler) HandleMsg(cfg *internal.Config, pctx context.Context, r *cache.RedisCache) (int64, error) {
	ok, s, l := internal.HandleMsgInput(cfg, m.message)
	if !ok {
		return -1, fmt.Errorf("message too big to processed: msgSize = %d, msgLen = %d", s, l)
	}

	m.logger.Info("message received", "senderUserID", m.sender.Id, "senderUserName", m.sender.Name, "message", m.message.Message)

	convID, err := m.handleTargetType(pctx)
	if err != nil {
		return -1, err
	}

	msgID, createdAt, err := m.d.InsertMessage(pctx, convID, m.sender.Id, m.message.Message)
	if err != nil {
		return -1, fmt.Errorf("failed to insert message: %v", err)
	}

	m.logger.Info(
		"message inserted",
		"target_type", m.message.TargetType,
		"target_id", m.message.TargetId,
		"message_id", msgID,
		"time", createdAt.String(),
	)

	return convID, nil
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

	convID, err := m.d.CreateDirectMessage(pctx, m.sender.Id, m.message.TargetId)
	if err != nil {
		return -1, err
	}

	return convID, nil
}

// returns (`convID`, `error`)
func (m *MessageHandler) handle_group_msg(pctx context.Context) (int64, error) {
	exist, err := m.d.UserExist(pctx, m.sender.Id)
	if err != nil {
		return -1, err
	}

	if !exist {
		return -1, fmt.Errorf("sender user does not exist: %d", m.sender.Id)
	}

	exist, err = m.d.GroupExist(pctx, m.message.TargetId)
	if err != nil {
		return -1, err
	}

	if !exist {
		return -1, fmt.Errorf("target group doesn't exist: %d", m.message.TargetId)
	}

	// NOTE: handling if user is in group is already part of `InsertMessage` database query
	return m.message.TargetId, nil
}
