package outbound

import (
	"context"
	"time"
)

// SessionDevice represents one active login session on a device.
type SessionDevice struct {
	JTI         string
	UserID      int64
	Exp         int64 // Unix timestamp
	UserAgent   string
	Revoked     bool
	DeviceToken string // device_id from metadata
	DeviceName  string
	CreatedAt   time.Time
}

// SessionDeviceRepository is the outbound port for session device persistence.
type SessionDeviceRepository interface {
	// Create inserts a new session device record after successful login.
	Create(ctx context.Context, s SessionDevice) error

	// CountActiveByUserID returns the count of non-revoked sessions for a user.
	CountActiveByUserID(ctx context.Context, userID int64) (int, error)

	// GetOldestActive returns the JTI of the oldest non-revoked session.
	// Returns ("", nil) if no session found.
	GetOldestActive(ctx context.Context, userID int64) (string, error)

	// RevokeByJTI marks a single session as revoked.
	RevokeByJTI(ctx context.Context, jti string) error

	// RevokeAllByUserID marks all sessions of a user as revoked (used on replay attack).
	RevokeAllByUserID(ctx context.Context, userID int64) error
}
