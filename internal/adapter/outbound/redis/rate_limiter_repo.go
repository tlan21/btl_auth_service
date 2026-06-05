package redisadapter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"auth_service_tryon/internal/domain"
)

type RateLimiterRepo struct {
	rdb *redis.Client
}

func NewRateLimiterRepo(rdb *redis.Client) *RateLimiterRepo {
	return &RateLimiterRepo{rdb: rdb}
}

// Increment atomically increments the counter. Returns ErrRateLimitExceeded if count > limit.
func (r *RateLimiterRepo) Increment(ctx context.Context, key string, limit int, ttl time.Duration) (int64, error) {
	pipe := r.rdb.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, fmt.Errorf("RateLimiterRepo.Increment: %w", err)
	}
	count := incr.Val()
	if int(count) > limit {
		return count, domain.ErrRateLimitExceeded
	}
	return count, nil
}

