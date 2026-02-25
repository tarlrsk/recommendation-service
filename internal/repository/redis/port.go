package redis

import (
	"context"
	"time"
)

type Port interface {
	SetCache(ctx context.Context, key string, value any, ttl time.Duration) error
	GetCache(ctx context.Context, key string, target any) (bool, error)
	DeleteByUserID(ctx context.Context, userId int64) error
}
