package cache

import (
	"booty/db"
	"booty/internal"
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	rdb    *redis.Client
	d      *db.DatabaseHandler
	logger *slog.Logger
	cfg    *internal.Config
}

func NewRedisCache(logger *slog.Logger, d *db.DatabaseHandler, cfg *internal.Config) *RedisCache {
	return &RedisCache{
		rdb:    nil,
		logger: logger,
		cfg:    cfg,
		d:      d,
	}
}

func (rc *RedisCache) Run(pctx context.Context) error {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: os.Getenv("REDIS_PASS"),
		DB:       0,
	})

	rc.rdb = rdb

	// NOTE: do i need it ???
	defer rc.rdb.Close()

	ticker := time.NewTicker(time.Duration(rc.cfg.Database.Interval) * time.Second)
	defer ticker.Stop()

	if err := rc.healthCheck(pctx); err != nil {
		return fmt.Errorf("redis health check failed after %d attempts: %w", rc.cfg.Database.HealthCheckAttempts, err)
	}

	rc.logger.Info("redis ping successful")
	rc.logger.Info("redis connection", "status", "success")

	if err := rc.preload(pctx); err != nil {
		return err
	}

	for {
		select {
		case <-pctx.Done():
			rc.logger.Info("redis shutdown initiated")

			done := make(chan struct{})
			go func() {
				rc.rdb.Close()
				close(done)
			}()

			select {
			case <-done:
				rc.logger.Info("redis connection closed gracefully")
			case <-time.After(10 * time.Second):
				rc.logger.Warn("redis connection forced to shutdown due to timeout")
			}
			return nil

		case <-ticker.C:
			if err := rc.healthCheck(pctx); err != nil {
				return fmt.Errorf("redis health check failed after %d attempts: %w", rc.cfg.Database.HealthCheckAttempts, err)
			} else {
				rc.logger.Info("redis ping successful")
			}
		}
	}
}

func (rc *RedisCache) preload(pctx context.Context) error {
	rc.logger.Info("preloading database data to redis")

	convIdsChan := make(chan int64, 10)

	err := rc.d.GetAllConvIds(pctx, convIdsChan)
	if err != nil {
		return err
	}

	for convID := range convIdsChan {
		userIdsChan := make(chan int64, 10)
		err := rc.d.GetUserByConvId(pctx, convID, userIdsChan)
		if err != nil {
			return err
		}

		for userID := range userIdsChan {
			err = rc.AddUserToConv(userID, convID)
			if err != nil {
				return err
			}
		}
	}

	rc.logger.Info("preload database data to redis done successfuly")
	return nil
}

func (rc *RedisCache) healthCheck(pctx context.Context) error {
	rc.logger.Info("starting redis health check")

	attempts := 1

	for {
		if attempts > rc.cfg.Database.HealthCheckAttempts {
			return fmt.Errorf("failed to connect to redis")
		}

		err := rc.rdb.Ping(pctx).Err()
		if err == nil {
			return nil
		}

		rc.logger.Warn("redis ping failed", "attempts", attempts, "error", err)

		select {
		case <-pctx.Done():
			return pctx.Err()
		case <-time.After(time.Duration(rc.cfg.Database.IntervalEachAttempt) * time.Millisecond):
			attempts++
		}
	}
}
