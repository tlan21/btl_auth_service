package outbound

import (
	"context"
	"time"
)

// SignKeyRepository manages temporary one-time signing keys for password reset.
// Redis key structure: temp_sig_key:{userID} → {sign_key, bound_user_id}
// Keys expire after use or TTL (rule #17: key is bound to a specific user_id to prevent IDOR).
type SignKeyRepository interface {
	// Save stores a temporary sign key bound to a specific user with TTL.
	Save(ctx context.Context, userID int64, signKey string, ttl time.Duration) error

	// Validate checks if the sign key exists and is bound to the given userID.
	Validate(ctx context.Context, userID int64, signKey string) (bool, error)

	// Delete removes the sign key (one-time use).
	Delete(ctx context.Context, userID int64) error
}
