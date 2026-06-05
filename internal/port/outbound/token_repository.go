package outbound

import (
	"context"
	"time"
)

// TokenPayload is stored in Redis for each active token.
type TokenPayload struct {
	UserID   int64  `json:"user_id"`
	UserUUID string `json:"user_uuid"`
	Phone    string `json:"phone"`
	Type     string `json:"type"` // "access" | "refresh"
	PairJTI  string `json:"pair_jti,omitempty"`
	Revoked  bool   `json:"revoked"`
	// Device fields — carried through token rotation
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
}

// TokenRepository is the outbound port for token state management in Redis.
type TokenRepository interface {
	// Save persists a token payload with the given TTL.
	Save(ctx context.Context, jti string, payload TokenPayload, ttl time.Duration) error

	// Get retrieves a token payload by JTI. Returns nil, nil if not found.
	Get(ctx context.Context, jti string) (*TokenPayload, error)

	// MarkUsed atomically marks a refresh token as used (for rotation).
	// Returns an error if already marked (replay detected).
	MarkUsed(ctx context.Context, jti string) error

	// IsUsed reports whether a refresh token has been used.
	IsUsed(ctx context.Context, jti string) (bool, error)

	// Revoke marks a token as revoked in Redis.
	Revoke(ctx context.Context, jti string) error

	// RevokeAllByUserID revokes all tokens for a user (on replay attack).
	RevokeAllByUserID(ctx context.Context, userID int64) error

	// AddToUserSet adds a JTI to the user's active token set.
	AddToUserSet(ctx context.Context, userID int64, jti string, ttl time.Duration) error
}
