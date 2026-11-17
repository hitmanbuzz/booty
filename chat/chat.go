package chat

import (
	"sync"

	"github.com/coder/websocket"
)

type ChatHandler struct {
	mu      sync.RWMutex
	Clients map[int64]*Client
}

func (ch *ChatHandler) Subscribe(conn *websocket.Conn, id int64) *Client {
	client := &Client{
		Id:   id,
		Conn: conn,
	}

	ch.mu.Lock()
	ch.Clients[id] = client
	ch.mu.Unlock()

	return client
}

func (ch *ChatHandler) Unsubsribe(id int64) {
	ch.mu.Lock()
	delete(ch.Clients, id)
	ch.mu.Unlock()
}
