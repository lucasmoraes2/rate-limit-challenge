package storage

import (
	"context"
	"time"
)

type Storage interface {
	IsBlocked(ctx context.Context, key string) (bool, error)

	Increment(ctx context.Context, key string, window time.Duration) (int, error)

	Block(ctx context.Context, key string, blockDuration time.Duration) error
}
