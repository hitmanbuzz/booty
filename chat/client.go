package chat

import (
	"booty/internal"
	"context"
	"fmt"
	"sync"

	"github.com/coder/websocket"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type Client struct {
	Id        int64
	Conn      *websocket.Conn
	Msg       Message
	closeOnce sync.Once
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		c.Conn.Close(websocket.StatusInternalError, "write failed")
	})
}

func (c *Client) SetUserId(gctx *gin.Context, cfg *internal.Config) error {
	session := sessions.Default(gctx)
	cookie := session.Get(cfg.Cookie.UserIdKey)
	if cookie == nil {
		return fmt.Errorf("error in getting userID from session cookie")
	}

	userID, ok := cookie.(int64)
	if !ok {
		return fmt.Errorf("invalid userID cookie value")
	}

	c.Id = userID
	return nil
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
