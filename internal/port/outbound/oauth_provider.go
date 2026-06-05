package outbound

import "context"

// OAuthUserInfo is the normalized user profile returned by any OAuth provider.
type OAuthUserInfo struct {
	ProviderUserID string
	Email          string
	DisplayName    string
	AccessToken    string // long-lived token (Facebook) or original token (Google)
}

// OAuthProvider is the outbound port for OAuth provider validation.
// Each provider (Google, Facebook) implements this interface.
type OAuthProvider interface {
	// ValidateToken validates the token from the client and returns normalized user info.
	// Returns domain.ErrOAuthTokenInvalid if the token is invalid or expired.
	// Returns domain.ErrOAuthAudienceMismatch if the audience doesn't match the configured client ID.
	ValidateToken(ctx context.Context, token, tokenType string) (*OAuthUserInfo, error)
}
