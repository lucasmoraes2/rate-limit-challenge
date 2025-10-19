package storage

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

const (
	prefixCount = "limiter:count:"
	prefixBlock = "limiter:block:"
)

type RedisStorage struct {
	Client *redis.Client
}

func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{Client: client}
}

func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	err := r.Client.Get(ctx, prefixBlock+key).Err()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	countKey := prefixCount + key

	pipe := r.Client.TxPipeline()

	countCmd := pipe.Incr(ctx, countKey)

	pipe.ExpireNX(ctx, countKey, window)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}

	return int(countCmd.Val()), nil
}

func (r *RedisStorage) Block(ctx context.Context, key string, blockDuration time.Duration) error {
	err := r.Client.Set(ctx, prefixBlock+key, "blocked", blockDuration).Err()
	if err != nil {
		return err
	}

	r.Client.Del(ctx, prefixCount+key)

	return nil
}
