package dto

// DeviceMetadata carries device information from the login request.
// device_id is mandatory (validated by the use case).
type DeviceMetadata struct {
	DeviceID   string
	DeviceOS   string
	DeviceName string
	OSVersion  string
	AppVersion string
}

// LoginPasswordRequest is the input for the login-by-password use case.
// Identifier can be email or phone number.
type LoginPasswordRequest struct {
	Identifier string // email or phone
	Password   string
	Metadata   DeviceMetadata
	UserAgent  string // from HTTP User-Agent header
}

// LoginResponse is returned after successful login.
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	UserID       int64  `json:"user_id"`
	UUID         string `json:"uuid"`
}

// RefreshTokenRequest is the input for token refresh.
type RefreshTokenRequest struct {
	RefreshToken string
}

// LogoutRequest is the input for logout.
type LogoutRequest struct {
	RefreshToken string
	AccessJTI    string
	UserID       int64
	Subject      string
}

// LoginOAuthRequest is the input for social login (Google OAuth2).
type LoginOAuthRequest struct {
	ProviderName        string         // "google"
	ProviderAccessToken string         // token from client
	ProviderTokenType   string         // "access_token" | "id_token" (Google only)
	Metadata            DeviceMetadata // device_id required
	UserAgent           string
}
