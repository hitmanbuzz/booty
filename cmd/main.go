package main

import (
	"booty/api"
	"booty/db"
	"booty/internal"
	"context"
	"log"
	"log/slog"
	"os"
	"sync"

	"github.com/joho/godotenv"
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

	config, err := internal.LoadConfig(content)
	if err != nil {
		log.Fatal("error reading config yaml file:", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	a := api.NewApiState(logger, config)

	d, err := db.NewDatabaseState(logger)
	if err != nil {
		logger.Error("error connecting database", "error", err)
		return
	}

	server_err := make(chan error, 1)
	db_err := make(chan error, 1)

	var wg sync.WaitGroup

	// api server
	wg.Go(func() {
		err := a.Run()
		if err != nil {
			server_err <- err
		}
	})

	wg.Go(func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		err := d.Run(ctx)
		if err != nil {
			db_err <- err
		}
	})

	// handle error through respective error channels
	wg.Go(func() {
		for {
			select {
			case err := <-server_err:
				logger.Error("error running api server", "error", err)
			case err := <-db_err:
				logger.Error("error connecting to database", "error", err)
			}
		}
	})

	wg.Wait()

	close(server_err)
	close(db_err)
}
