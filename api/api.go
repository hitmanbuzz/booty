package api

import (
	"booty/chat"
	"booty/internal"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type apiHandler struct {
	httpServer *http.Server
	engine     *gin.Engine
	route      *apiRoute
	logger     *slog.Logger
	cfg        *internal.Config
	addr       string
}

func NewApiHandler(logger *slog.Logger, cfg *internal.Config) *apiHandler {
	// TODO: put a reverse proxy and trust on that ip in the trust-proxy list
	engine := gin.Default()
	addr := fmt.Sprintf("%s:%s", cfg.Server.Ip, cfg.Server.Port)

	httpServer := &http.Server{
		Addr:         addr,
		Handler:      engine.Handler(),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return &apiHandler{
		httpServer: httpServer,
		engine:     engine,
		route: &apiRoute{
			logger: logger,
			chatHandler: &chat.ChatHandler{
				Clients: make(map[int64]*chat.Client),
			},
			config: cfg,
		},
		logger: logger,
		addr:   addr,
		cfg:    cfg,
	}
}

func (a *apiHandler) logRoutes() {
	routes := a.engine.Routes()

	for _, r := range routes {
		a.logger.Info("route", "method", r.Method, "path", r.Path)
	}
}

func (a *apiHandler) Shutdown(pctx context.Context) error {
	return a.httpServer.Shutdown(pctx)
}

func (a *apiHandler) Run() error {
	a.engine.GET("/ws", a.route.websocket)
	a.logRoutes()
	return a.httpServer.ListenAndServe()
}
