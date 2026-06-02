package limiter

import "context"

type RateLimiter interface {
	// Allow returns true when an event is permitted and false when it is rate-limited.
	Allow(ctx context.Context, key string) (bool, error)
	Close() error
}

// Config holds the shared settings for a limiter.
type Config struct {
	Capacity int64
	Rate     float64 // events per second
}
