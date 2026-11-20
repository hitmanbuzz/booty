package chat

import (
	"booty/internal"
	"fmt"
	"log/slog"
)

type ConversationHandler struct {
	conv   internal.RequestConv
	logger *slog.Logger
}

func NewConversationHandler(conv internal.RequestConv, logger *slog.Logger) *ConversationHandler {
	return &ConversationHandler{
		conv:   conv,
		logger: logger,
	}
}

func (ch *ConversationHandler) Handle() error {
	switch ch.conv.ConvType {
	case "direct":
		// user id
		// NOTE: as long as the target user exist, it will create or get the existing conversation id
		// targetUserID := ch.conv.TargetId
	case "group":
		// group id
		// NOTE: group should exist if not it will not work
		// it will also fail if user is not part of the group
		// groupID := ch.conv.TargetId
	default:
		return fmt.Errorf("invalid conversation group type: %s", ch.conv.ConvType)
	}

	return nil
}
