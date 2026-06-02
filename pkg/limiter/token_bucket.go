package limiter

import (
	"context"
	"errors"
	"time"
)

type TokenBucket struct {
	capacity int64
	rate     float64
	tokens   chan struct{}
	quit     chan struct{}
}

func NewTokenBucket(cfg Config) (*TokenBucket, error) {
	if cfg.Capacity <= 0 || cfg.Rate <= 0 {
		return nil, errors.New("capacity and rate must be positive")
	}

	bucket := &TokenBucket{
		capacity: cfg.Capacity,
		rate:     cfg.Rate,
		tokens:   make(chan struct{}, cfg.Capacity),
		quit:     make(chan struct{}),
	}

	for i := int64(0); i < cfg.Capacity; i++ {
		bucket.tokens <- struct{}{}
	}

	interval := time.Duration(float64(time.Second) / cfg.Rate)
	if interval <= 0 {
		interval = time.Millisecond
	}

	go bucket.refillLoop(interval)
	return bucket, nil
}

func (b *TokenBucket) refillLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			select {
			case b.tokens <- struct{}{}:
			default:
			}
		case <-b.quit:
			return
		}
	}
}

func (b *TokenBucket) Allow(ctx context.Context, key string) (bool, error) {
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case <-b.tokens:
		return true, nil
	default:
		return false, nil
	}
}

func (b *TokenBucket) Close() error {
	close(b.quit)
	return nil
}
