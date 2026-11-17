package chat

import (
	"context"
	"fmt"

	"github.com/coder/websocket"
)

type Client struct {
	Id   int64
	Conn *websocket.Conn
}

// read the message send by the client
//
// `maxMsgLen` is the max characters length allowed in the message, will reject it is more than that
func (c *Client) Read(pctx context.Context, maxMsgLen int) (Message, error) {
	ctx, cancel := context.WithCancel(pctx)
	defer cancel()

	_, data, err := c.Conn.Read(ctx)
	if err != nil {
		return nil, err
	}

	text := []rune(string(data))
	if len(text) > maxMsgLen {
		return nil, fmt.Errorf("chat max allowed character length reached: %d", len(text))
	}

	// TODO: accept structured json request from the client

	return MessageText{
		Data: data,
	}, nil
}
