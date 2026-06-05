package domain

import "errors"

var (
	ErrInvalidUserID            = errors.New("invalid user id")
	ErrInvalidPhone             = errors.New("invalid phone number format")
	ErrUserNotFound             = errors.New("user not found")
	ErrAccountSuspended         = errors.New("account suspended")
	ErrAccountDeleted           = errors.New("account deleted")
	ErrSignKeyInvalid           = errors.New("sign key is invalid or expired")
	ErrSignKeyUserMismatch      = errors.New("sign key does not belong to this user")
	ErrRateLimitExceeded        = errors.New("rate limit exceeded")
	ErrPasswordEmpty            = errors.New("password must not be empty")
	ErrInvalidCredentials       = errors.New("phone or password is incorrect")
	ErrAccountNotVerified       = errors.New("account phone is not verified")
	ErrDeviceIDRequired         = errors.New("device_id is required")
	ErrSessionNotFound          = errors.New("session not found")
	ErrOAuthTokenInvalid        = errors.New("oauth token is invalid or expired")
	ErrOAuthAudienceMismatch    = errors.New("oauth token audience does not match client id")
	ErrOAuthProviderUnsupported = errors.New("oauth provider is not supported")
	ErrEmailAlreadyTaken        = errors.New("email is already registered")
)
