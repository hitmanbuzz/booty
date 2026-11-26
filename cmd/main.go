package main

import (
	"booty/api"
	"booty/cache"
	"booty/db"
	"booty/internal"
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/sync/errgroup"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error reading env file:", err)
	}

	content, err := os.ReadFile("config.yaml")
	if err != nil {
		log.Fatal("error reading config yaml file:", err)
	}

	cfg, err := internal.LoadConfig(content)
	if err != nil {
		log.Fatal("error reading config yaml file:", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// log all key value pair for config
	internal.LogConfig(cfg, logger)

	// database instance
	d, err := db.NewDatabaseHandler(logger, &cfg)
	if err != nil {
		logger.Error("error connecting database", "error", err)
		return
	}

	// redis instance
	r := cache.NewRedisCache(logger, d, &cfg)

	// api server instance
	a, err := api.NewApiHandler(logger, &cfg, d, r)
	if err != nil {
		logger.Error("error initializing api server instance", "error", err)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// TODO: don't exit the program if database connection fail
	// retry it every set of seconds in background
	// give error if `api` service try to access database when it is not connected
	g, gctx := errgroup.WithContext(ctx)

	// api server
	g.Go(func() error {
		if err := a.Run(); err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	})

	// database
	g.Go(func() error {
		err := d.Run(gctx)
		if err != nil {
			return err
		}
		return nil
	})

	// redis
	g.Go(func() error {
		err := r.Run(gctx)
		if err != nil {
			return err
		}
		return nil
	})

	// handle context cancel from all goroutines
	g.Go(func() error {
		<-gctx.Done()

		logger.Info("server shutting down")
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := a.Shutdown(sctx); err != nil {
			return fmt.Errorf("server forced to shutdown: %w", err)
		}

		logger.Info("server shutdown gracefully")
		return nil
	})

	if err := g.Wait(); err != nil {
		logger.Error("error waiting group", "error", err)
	} else {
		logger.Info("all services shutdown gracefully")
	}
}
