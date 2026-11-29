package api

import (
	"booty/cache"
	"booty/chat"
	"booty/db"
	"booty/internal"
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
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

func NewApiHandler(logger *slog.Logger, cfg *internal.Config, d *db.DatabaseHandler, r *cache.RedisCache) (*apiHandler, error) {
	authKey, err := base64.StdEncoding.DecodeString(os.Getenv("SESSION_AUTH_KEY"))
	if err != nil {
		return nil, fmt.Errorf("invalid session auth key: %v", err)
	}

	encryptKey, err := base64.StdEncoding.DecodeString(os.Getenv("SESSION_ENCRYPT_KEY"))
	if err != nil {
		return nil, fmt.Errorf("invalid session encrypt key: %v", err)
	}

	store := cookie.NewStore(authKey, encryptKey)
	store.Options(sessions.Options{
		Path:     "/",
		Domain:   cfg.Cookie.Domain,
		MaxAge:   cfg.Cookie.Age,
		Secure:   cfg.Cookie.Secure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	// TODO: put a reverse proxy and trust on that ip in the trust-proxy list
	gin.SetMode(os.Getenv("GIN_MODE"))
	engine := gin.Default()
	engine.Use(sessions.Sessions("booty_session", store))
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
			logger:      logger,
			chatHandler: chat.NewChatHandler(cfg, logger, d, r),
			config:      cfg,
			d:           d,
		},
		logger: logger,
		addr:   addr,
		cfg:    cfg,
	}, nil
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
	a.engine.POST("/register", a.route.register)
	a.engine.POST("/login", a.route.login)

	// NOTE: implement a way in which the server send a token which indicate the user is connected
	// to websocket (the server also store the token to verify), and use that token to allow using `POST` routes
	//
	// token will be refresh/renew everytime the user reconnect to websocket
	// delete the existing user token from the server once the user disconnected to free memory

	// `auth` require routes
	auth := a.engine.Group("/")
	auth.Use(internal.AuthMiddleware(a.cfg))
	{
		auth.GET("/ws", a.route.websocket)
		auth.POST("/message", a.route.message)
		auth.POST("/create-group", a.route.create_group)
		auth.POST("/join-group", a.route.join_group)

		auth.GET("/fetch-messages", a.route.fetch_messages)
	}

	a.logRoutes()
	return a.httpServer.ListenAndServe()
}
