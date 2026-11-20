package chat

import (
	"booty/internal"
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
	closeOnce sync.Once
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		c.Conn.Close(websocket.StatusInternalError, "write failed")
	})
}

// this is use to store websocket connections internally in go in memory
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
