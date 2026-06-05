package outbound

import (
	"context"
	"time"
)

// RateLimiter is the outbound port for rate limiting stored in Redis.
type RateLimiter interface {
	// Increment increments the counter for a given key and checks against limit.
	// Returns the current count after increment.
	// Returns ErrRateLimitExceeded if count > limit after increment.
	Increment(ctx context.Context, key string, limit int, ttl time.Duration) (int64, error)
}
