package db

import (
	"booty/internal"
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type databaseHandler struct {
	dbUrl  string
	pool   *pgxpool.Pool
	cfg    internal.Config
	logger *slog.Logger
}

func NewDatabaseHandler(logger *slog.Logger, cfg internal.Config) (*databaseHandler, error) {
	dbname := os.Getenv("DB_NAME")
	dbuser := os.Getenv("DB_USER")
	dbpass := os.Getenv("DB_PASS")
	dbUrl := fmt.Sprintf("postgresql://%s:%s@localhost:5432/%s", dbuser, dbpass, dbname)

	return &databaseHandler{
		pool:   nil,
		logger: logger,
		dbUrl:  dbUrl,
		cfg:    cfg,
	}, nil
}

func (d *databaseHandler) Run(pctx context.Context) error {
	if d.pool == nil {
		pool, err := pgxpool.New(pctx, d.dbUrl)
		if err != nil {
			return err
		}
		d.pool = pool
	}

	d.logger.Info("database connected successfully")

	ticker := time.NewTicker(time.Duration(d.cfg.Database.Interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-pctx.Done():
			d.logger.Info("database shutdown initiated")

			done := make(chan struct{})
			go func() {
				d.pool.Close()
				close(done)
			}()

			select {
			case <-done:
				d.logger.Info("database connection pool closed gracefully")
			case <-time.After(10 * time.Second):
				d.logger.Warn("database connection pool forced to shutdown due to timeout")
			}
			return nil

		case <-ticker.C:
			if err := d.healthCheck(pctx); err != nil {
				return fmt.Errorf("database health check failed after %d attempts: %w", d.cfg.Database.HealthCheckAttempts, err)
			}
			d.logger.Info("database ping successful")
		}
	}
}

func (d *databaseHandler) healthCheck(pctx context.Context) error {
	d.logger.Info("starting database health check")

	for i := 1; i <= d.cfg.Database.HealthCheckAttempts; i++ {
		err := d.pool.Ping(pctx)
		if err == nil {
			return nil
		}

		d.logger.Warn("database ping failed", "attempt", i, "error", err)

		select {
		case <-pctx.Done():
			return pctx.Err()
		case <-time.After(time.Duration(d.cfg.Database.IntervalEachAttempt) * time.Millisecond):
		}
	}

	return nil
}
