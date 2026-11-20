package cache

import (
	"context"
	"fmt"
	"time"
)

func (rc *RedisCache) AddUser(userID int64, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	key := fmt.Sprintf("user:%d", userID)
	err := rc.rdb.HSet(ctx, key,
		"user_id", userID,
		"name", name,
	).Err()
	if err != nil {
		rc.logger.Error("failed to add user to redis", "userID", userID, "name", name)
		return err
	}

	rc.logger.Info("client added to redis", "userID", userID, "name", name)
	return nil
}

func (rc *RedisCache) RemoveUser(userID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	key := fmt.Sprintf("user:%d", userID)
	err := rc.rdb.Del(ctx, key).Err()
	if err != nil {
		rc.logger.Warn("failed to remove user from redis", "userID", userID, "reason", "not online")
	} else {
		rc.logger.Info("user remove from redis", "userID", userID)
	}
}
