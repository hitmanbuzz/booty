package chat

import (
	"booty/internal"
	"sync"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

type Client struct {
	// `userID`
	Id        int64
	Name      string
	Conn      *websocket.Conn
	closeOnce sync.Once
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		c.Conn.Close(websocket.StatusInternalError, "write failed")
	})
}

// this is use to store websocket connections internally in go in memory
func (c *Client) SetUser(gctx *gin.Context, cfg *internal.Config) error {
	userName, userId, err := internal.GetUserFromCookie(gctx, cfg)
	if err != nil {
		return err
	}

	c.Id = userId
	c.Name = userName
	return nil
}
