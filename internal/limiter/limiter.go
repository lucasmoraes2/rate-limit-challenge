package limiter

import (
	"context"
	"rate-limiter-challenge/internal/infra/storage"
	"time"
)

type RateLimiter struct {
	Storage storage.Storage
}

func NewRateLimiter(storage storage.Storage) *RateLimiter {
	return &RateLimiter{Storage: storage}
}

func (l *RateLimiter) AllowRequest(
	ctx context.Context,
	key string,
	maxReqs int,
	window time.Duration,
	blockDuration time.Duration,
) (bool, error) {

	blocked, err := l.Storage.IsBlocked(ctx, key)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, nil
	}

	count, err := l.Storage.Increment(ctx, key, window)
	if err != nil {
		return false, err
	}

	if count > maxReqs {
		if err := l.Storage.Block(ctx, key, blockDuration); err != nil {
			return false, err
		}
		return false, nil
	}

	return true, nil
}
