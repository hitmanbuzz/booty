package chat

import (
	"booty/internal"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/coder/websocket"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type Client struct {
	// `userID`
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

	var message Message

	// TODO: only allow text message type
	_, data, err := c.Conn.Read(ctx)
	if err != nil {
		return message, err
	}

	err = json.NewDecoder(bytes.NewReader(data)).Decode(&message)
	if err != nil {
		return message, err
	}

	text := []rune(string(message.Msg))
	if len(text) > maxMsgLen {
		return message, fmt.Errorf("chat max allowed character length reached: %d", len(text))
	}

	return message, nil
}
