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
