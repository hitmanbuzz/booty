package api

import (
	"booty/chat"
	"booty/internal"
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
)

type apiState struct {
	engine *gin.Engine
	route  apiRoute
	logger *slog.Logger
	config internal.Config
	addr   string
}

func NewApiState(logger *slog.Logger, config internal.Config) *apiState {
	// TODO: put a reverse proxy and trust on that ip in the trust-proxy list
	engine := gin.Default()
	addr := fmt.Sprintf("%s:%s", config.Server.Ip, config.Server.Port)

	return &apiState{
		engine: engine,
		route: apiRoute{
			logger: logger,
			chatHandler: &chat.ChatHandler{
				Clients: []*chat.Client{},
			},
			config: config,
		},
		logger: logger,
		addr:   addr,
		config: config,
	}
}

func (as *apiState) logRoutes() {
	routes := as.engine.Routes()

	for _, r := range routes {
		as.logger.Info("route", "method", r.Method, "path", r.Path)
	}
}

func (as *apiState) Run() error {
	as.engine.GET("/ws", as.route.websocket)

	as.logRoutes()

	return as.engine.Run(as.addr)
}
