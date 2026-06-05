package outbound

import (
	"context"

	"auth_service_tryon/internal/domain/entity"
)

// SocialAccountRepository is the outbound port for social account persistence.
type SocialAccountRepository interface {
	// GetByProvider retrieves a social account by provider name and provider user ID.
	// Returns domain.ErrUserNotFound if not found.
	GetByProvider(ctx context.Context, providerName, providerUserID string) (*entity.SocialAccount, error)

	// Upsert inserts or updates a social account record (update access_token, display_name).
	Upsert(ctx context.Context, sa *entity.SocialAccount) (*entity.SocialAccount, error)
}
