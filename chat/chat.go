package chat

import (
	"context"
	"log/slog"
	"sync"

	"github.com/coder/websocket"
	"golang.org/x/sync/errgroup"
)

type ChatHandler struct {
	mu      sync.RWMutex
	clients map[int64]*Client
	logger  *slog.Logger
}

func NewChatHandler(logger *slog.Logger) *ChatHandler {
	return &ChatHandler{
		mu:      sync.RWMutex{},
		clients: map[int64]*Client{},
		logger:  logger,
	}
}

func (ch *ChatHandler) Broadcast(pctx context.Context, userID int64, msg Message) error {
	ch.mu.RLock()
	clients := make([]*Client, 0, len(ch.clients))
	for _, c := range ch.clients {
		if c.Id == userID {
			continue
		}
		clients = append(clients, c)
	}
	ch.mu.RUnlock()

	g, ctx := errgroup.WithContext(pctx)
	g.SetLimit(32)

	for _, c := range clients {
		g.Go(func() error {
			msgHandler := NewMessageHandler(c, msg, ch.logger)
			err := msgHandler.SendMsg(ctx)
			if err != nil {
				ch.Unsubscribe(c)
				return err
			}

			return nil
		})
	}

	return g.Wait()
}

func (ch *ChatHandler) Subscribe(conn *websocket.Conn, client *Client) {
	ch.mu.Lock()
	old, exist := ch.clients[client.Id]
	ch.clients[client.Id] = client
	ch.mu.Unlock()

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
