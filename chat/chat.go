package chat

import "sync"

type ChatHandler struct {
	mu      sync.RWMutex
	Clients []*Client
}

func (ch *ChatHandler) Subscribe(client *Client) {
	ch.mu.Lock()
	ch.Clients = append(ch.Clients, client)
	ch.mu.Unlock()
}

func (ch *ChatHandler) Unsubsribe(client *Client) {
	ch.mu.Lock()

}
