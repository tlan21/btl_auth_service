package outbound

import (
	"context"
	"time"

	"auth_service_tryon/internal/domain/entity"
)

// CacheRepository is the outbound port for caching user data in Redis.
// This is the first-tier lookup before hitting PostgreSQL (rule #9).
type CacheRepository interface {
	// GetUser retrieves a cached UserAccount by user ID.
	// Returns (nil, nil) if key does not exist (cache miss, not an error).
	GetUser(ctx context.Context, id int64) (*entity.UserAccount, error)

	// SetUser caches a UserAccount with a time-to-live duration.
	// Typical TTL: 30 days for user lookups.
	SetUser(ctx context.Context, user *entity.UserAccount, ttl time.Duration) error

	// InvalidateUser removes the cache entry for a user ID.
	// Called after user modifications to ensure next read hits DB.
	InvalidateUser(ctx context.Context, id int64) error
}
