package chat

import (
	"booty/cache"
	"booty/db"
	"booty/internal"
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/coder/websocket"
	// "golang.org/x/sync/errgroup"
)

type ChatHandler struct {
	mu      sync.RWMutex
	clients map[int64]*Client
	logger  *slog.Logger
	d       *db.DatabaseHandler
	r       *cache.RedisCache
}

func NewChatHandler(logger *slog.Logger, d *db.DatabaseHandler, r *cache.RedisCache) *ChatHandler {
	return &ChatHandler{
		mu:      sync.RWMutex{},
		clients: map[int64]*Client{},
		logger:  logger,
		d:       d,
		r:       r,
	}
}

func (ch *ChatHandler) Handle(pctx context.Context, msg internal.RequestMsg, senderID int64) error {
	ch.logger.Info("message received", "message", msg.Message)

	convID, err := ch.handleTargetType(pctx, msg, senderID)
	if err != nil {
		return err
	}

	msgID, createdAt, err := ch.d.InsertMessage(pctx, convID, senderID, msg.Message)
	if err != nil {
		return fmt.Errorf("failed to insert message: %v", err)
	}

	ch.logger.Info("message inserted", "target_type", msg.TargetType, "target_id", msg.TargetId, "message_id", msgID, "time", createdAt.String())

	// err = ch.broadcast(pctx, senderID, msgID, msg)
	// if err != nil {
	// 	return err
	// }

	return nil
}

func (ch *ChatHandler) handleTargetType(pctx context.Context, msg internal.RequestMsg, senderID int64) (int64, error) {
	switch msg.TargetType {
	case "direct":
		return ch.handle_direct_msg(pctx, msg, senderID)
	case "group":
		return ch.handle_group_msg(pctx, msg, senderID)
	default:
		return -1, fmt.Errorf("invalid target_type: %s", msg.TargetType)
	}
}

func (ch *ChatHandler) handle_direct_msg(pctx context.Context, msg internal.RequestMsg, senderID int64) (int64, error) {
	exist, err := ch.d.UserExist(pctx, senderID)
	if err != nil {
		return -1, err
	}

	if !exist {
		return -1, fmt.Errorf("sender user does not exist: %d", senderID)
	}

	exist, err = ch.d.UserExist(pctx, msg.TargetId)
	if err != nil {
		return -1, err
	}

	if !exist {
		return -1, fmt.Errorf("target user does not exist: %d", msg.TargetId)
	}

	convID, err := ch.d.QueryDirectMessage(pctx, senderID, msg.TargetId)
	if err != nil {
		return -1, err
	}

	return convID, nil
}

func (ch *ChatHandler) handle_group_msg(pctx context.Context, msg internal.RequestMsg, senderID int64) (int64, error) {
	// convID, err := ch.d

	return -1, nil
}

// func (ch *ChatHandler) broadcast(pctx context.Context, userID int64, msgID int64, msg Message) error {
// 	ch.mu.RLock()
// 	clients := make([]*Client, 0, len(ch.clients))
// 	for _, c := range ch.clients {
// 		if c.Id == userID {
// 			continue
// 		}
// 		clients = append(clients, c)
// 	}
// 	ch.mu.RUnlock()

// 	g, ctx := errgroup.WithContext(pctx)
// 	g.SetLimit(32)

// 	for _, c := range clients {
// 		g.Go(func() error {
// 			msgHandler := NewMessageHandler(c, msg, ch.logger)
// 			err := msgHandler.SendMsg(ctx)
// 			if err != nil {
// 				ch.Unsubscribe(c)
// 				return err
// 			}

// 			ch.logger.Info("message sent", "sender", userID, "receiver", c.Id, "message_id", msgID)
// 			return nil
// 		})
// 	}

// 	return g.Wait()
// }

func (ch *ChatHandler) Subscribe(conn *websocket.Conn, client *Client) {
	ch.mu.Lock()
	old, exist := ch.clients[client.Id]
	ch.clients[client.Id] = client
	ch.mu.Unlock()

	// ch.r.AddUser(client.Id, client)

	if exist {
		old.close()
	}

	ch.logger.Info("client connected", "status", "subscribe", "userID", client.Id)
}

func (ch *ChatHandler) Unsubscribe(client *Client) {
	ch.mu.Lock()
	if old, exist := ch.clients[client.Id]; exist && old == client {
		delete(ch.clients, client.Id)
	}
	ch.mu.Unlock()

	client.close()
	ch.logger.Info("client disconnected", "status", "unsubscribe", "userID", client.Id)
}
