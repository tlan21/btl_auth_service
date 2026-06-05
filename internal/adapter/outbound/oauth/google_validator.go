package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/pkg/logger"
)

const (
	googleTokenInfoURL = "https://www.googleapis.com/oauth2/v3/tokeninfo"
	googleUserInfoURL  = "https://www.googleapis.com/oauth2/v3/userinfo"
)

// GoogleOAuthValidator validates Google access_token or id_token.
// Implements port/outbound.OAuthProvider.
type GoogleOAuthValidator struct {
	clientIDs  []string
	httpClient *http.Client
	log        *logger.Logger
}

// NewGoogleOAuthValidator creates a new Google OAuth validator.
func NewGoogleOAuthValidator(clientIDs []string, log *logger.Logger) *GoogleOAuthValidator {
	return &GoogleOAuthValidator{
		clientIDs:  clientIDs,
		httpClient: &http.Client{Timeout: 5 * time.Second},
		log:        log,
	}
}

// ValidateToken validates a Google token (access_token or id_token).
// tokenType: "access_token" → calls tokeninfo + optionally userinfo for display name
// tokenType: "id_token"     → calls tokeninfo with id_token param
func (v *GoogleOAuthValidator) ValidateToken(ctx context.Context, token, tokenType string) (*outbound.OAuthUserInfo, error) {
	const fn = "GoogleOAuthValidator.ValidateToken"

	if tokenType == "" {
		tokenType = "access_token"
	}

	url := fmt.Sprintf("%s?%s=%s", googleTokenInfoURL, tokenType, token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: build request: %w", fn, err)
	}

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: tokeninfo call: %w", fn, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		v.log.Warn(fn, "tokeninfo_rejected", "status", resp.StatusCode)
		return nil, domain.ErrOAuthTokenInvalid
	}

	var tokenInfo struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
		Aud   string `json:"aud"`
		Azp   string `json:"azp"`
		Name  string `json:"name"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &tokenInfo); err != nil {
		return nil, fmt.Errorf("%s: unmarshal tokeninfo: %w", fn, err)
	}
	if tokenInfo.Error != "" || tokenInfo.Sub == "" {
		v.log.Warn(fn, "tokeninfo_invalid", "error", tokenInfo.Error)
		return nil, domain.ErrOAuthTokenInvalid
	}

	if !v.isValidAudience(tokenInfo.Aud) && !v.isValidAudience(tokenInfo.Azp) {
		v.log.Warn(fn, "audience_mismatch", "aud", tokenInfo.Aud)
		return nil, domain.ErrOAuthAudienceMismatch
	}

	displayName := tokenInfo.Name
	if tokenType == "access_token" && displayName == "" {
		displayName = v.fetchUserDisplayName(ctx, token)
	}

	return &outbound.OAuthUserInfo{
		ProviderUserID: tokenInfo.Sub,
		Email:          tokenInfo.Email,
		DisplayName:    displayName,
		AccessToken:    token,
	}, nil
}

func (v *GoogleOAuthValidator) isValidAudience(aud string) bool {
	for _, id := range v.clientIDs {
		if id == aud {
			return true
		}
	}
	return false
}

func (v *GoogleOAuthValidator) fetchUserDisplayName(ctx context.Context, accessToken string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserInfoURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := v.httpClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return ""
	}
	defer resp.Body.Close()
	var info struct {
		Name string `json:"name"`
	}
	b, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(b, &info)
	return info.Name
}
