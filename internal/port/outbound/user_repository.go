package outbound

import (
	"context"

	"auth_service_tryon/internal/domain/entity"
)

// UserRepository is the outbound port for user persistence.
type UserRepository interface {
	GetByPhone(ctx context.Context, phone string) (*entity.UserAccount, error)
	GetByUUID(ctx context.Context, uuid string) (*entity.UserAccount, error)
	GetByID(ctx context.Context, id int64) (*entity.UserAccount, error)
	GetByEmail(ctx context.Context, email string) (*entity.UserAccount, error)

	// CreateEmailUser creates a new user for email+password registration.
	// Sets status='active' and phone_verified=true atomically.
	CreateEmailUser(ctx context.Context, email, fullName, passwordHash string) (*entity.UserAccount, error)

	// CreateOAuthUser creates a new user for OAuth login (no phone, no password).
	CreateOAuthUser(ctx context.Context, email, displayName string) (*entity.UserAccount, error)

	UpdatePassword(ctx context.Context, userID int64, hash string, verified bool) error
	UpdateProfile(ctx context.Context, userID int64, email, fullName, address string) error
}
