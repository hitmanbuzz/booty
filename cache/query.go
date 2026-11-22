package cache

import (
	"context"
	"fmt"
	"time"
)

func (rc *RedisCache) AddUser(userID int64, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := rc.rdb.SAdd(ctx, "online_users", userID).Err()
	if err != nil {
		return err
	}

	rc.logger.Info("client added to redis", "userID", userID, "name", name)
	return nil
}

func (rc *RedisCache) RemoveUser(userID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := rc.rdb.SRem(ctx, "online_users", userID).Err()
	if err != nil {
		rc.logger.Warn("failed to remove user from redis online_users", "userID", userID, "reason", "not online")
	} else {
		rc.logger.Info("user remove from redis online_users", "userID", userID)
	}
}

// NOTE: only use this when preloading the data from `database` so that it can avoid database query for every query
//
// also use this when user join new conversation while online to update (first store in database then store in redis)
func (rc *RedisCache) AddUserToConv(userID int64, convID int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	key := fmt.Sprintf("conv:%d", userID)
	err := rc.rdb.SAdd(ctx, key, convID).Err()
	if err != nil {
		return err
	}

	rc.logger.Info("user added to redis conversation cache", "convID", convID, "userID", userID)
	return nil
}

func (rc *RedisCache) RemoveUserFromConv(userID int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	key := fmt.Sprintf("conv:%d", userID)
	err := rc.rdb.SRem(ctx, key, userID).Err()
	if err != nil {
		return err
	}

	rc.logger.Info("user remove from redis conversation cache", "userID", userID)
	return nil
}
