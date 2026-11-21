package chat

import (
	"booty/cache"
	"booty/db"
	"booty/internal"
	"context"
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

func (ch *ChatHandler) Handle(pctx context.Context, msg internal.RequestMsg, sender *internal.MsgUser) error {
	msgHandler := NewMessageHandler(sender, msg, ch.logger, ch.d)
	err := msgHandler.HandleMsg(pctx, ch.r)
	if err != nil {
		return err
	}

	return nil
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

	ch.r.AddUser(client.Id, client.Name)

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

	ch.r.RemoveUser(client.Id)

	client.close()
	ch.logger.Info("client disconnected", "status", "unsubscribe", "userID", client.Id)
}
