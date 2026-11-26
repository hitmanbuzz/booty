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
		return err
	}

	rc.logger.Info("client added to redis", "userID", userID, "name", name)
	return nil
}

func (rc *RedisCache) RemoveUser(userID int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	key := fmt.Sprintf("user:%d", userID)
	result, err := rc.rdb.Del(ctx, key).Result()
	if err != nil {
		return err
	}

	if result == 1 {
		rc.logger.Info("user remove from redis cache", "userID", userID)
	} else {
		rc.logger.Warn("user failed to remove from redis cache due to not found in it")
	}

	return nil
}

// NOTE: only use this when preloading the data from `database` so that it can avoid database query for every query
//
// also use this when user join new conversation while online to update (first store in database then store in redis)
//
// FIX: remove user when from set when `unsubscribe`
func (rc *RedisCache) AddUserToConv(userID int64, convID int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	key := fmt.Sprintf("conv:%d", convID)
	result, err := rc.rdb.SAdd(ctx, key, userID).Result()
	if err != nil {
		return err
	}

	// FIX: new user connected get log `already exist` which doesn't make sense
	// probaby the `redis` `Result` method kinda fuck up or I messed up its interpretation
	if result == 1 {
		rc.logger.Info("conversation added to user", "userID", userID, "convID", convID)
	} else {
		rc.logger.Info("conversation already exist for user", "userID", userID, "convID", convID)
	}

	return nil
}

func (rc *RedisCache) UserInConv(convID int64, userID int64) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	key := fmt.Sprintf("conv:%d", convID)
	exist, err := rc.rdb.SIsMember(ctx, key, userID).Result()
	if err != nil {
		return false, err
	}

	return exist, nil
}
