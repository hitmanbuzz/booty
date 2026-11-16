package db

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type databaseState struct {
	dbUrl  string
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func NewDatabaseState(logger *slog.Logger) (*databaseState, error) {
	dbname := os.Getenv("DB_NAME")
	dbuser := os.Getenv("DB_USER")
	dbpass := os.Getenv("DB_PASS")
	dbUrl := fmt.Sprintf("postgresql://%s:%s@localhost:5432/%s", dbuser, dbpass, dbname)

	return &databaseState{
		pool:   nil,
		logger: logger,
		dbUrl:  dbUrl,
	}, nil
}

func (dbs *databaseState) Run(pctx context.Context) error {
	if dbs.pool == nil {
		pool, err := pgxpool.New(pctx, dbs.dbUrl)
		if err != nil {
			return err
		}
		dbs.pool = pool
	}

	dbs.logger.Info("database connected successfully")
	return nil
}

func (dbs *databaseState) healthCheck(pctx context.Context) error {

	return nil
}
