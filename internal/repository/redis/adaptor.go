package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type adaptor struct {
	client *redis.Client
}

func NewAdaptor(client *redis.Client) Port {
	return &adaptor{client: client}
}

func (a *adaptor) SetCache(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return a.client.Set(ctx, key, data, ttl).Err()
}

func (a *adaptor) GetCache(ctx context.Context, key string, target any) (bool, error) {
	val, err := a.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		fmt.Printf("Error fetching from Redis: %v\n", err)
		return false, err
	}
	err = json.Unmarshal([]byte(val), target)
	return true, err
}

func (a *adaptor) DeleteByUserID(ctx context.Context, userId int64) error {
	pattern := fmt.Sprintf("rec:user:%d:limit:*", userId)

	var cursor uint64
	for {
		keys, nextCursor, err := a.client.Scan(ctx, cursor, pattern, 10).Result()
		if err != nil {
			return fmt.Errorf("failed to scan redis keys: %w", err)
		}

		if len(keys) > 0 {
			if err := a.client.Del(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("failed to delete redis keys: %w", err)
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return nil
}
