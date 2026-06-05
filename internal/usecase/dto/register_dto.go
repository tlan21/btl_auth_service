package dto

// RegisterRequest is the input for the Register use case (email + password, no OTP).
type RegisterRequest struct {
	Email     string
	Password  string
	FullName  string
	Metadata  DeviceMetadata
	UserAgent string
	RequestID string
}

// RegisterPhoneRequest is kept for backward compatibility with existing tests.
type RegisterPhoneRequest struct {
	Phone      string
	Email      string
	FullName   string
	DeviceID   string
	DeviceOS   string
	DeviceName string
	OSVersion  string
	AppVersion string
	RequestID  string
}

// RegisterPhoneResponse is the output for the RegisterPhone use case.
type RegisterPhoneResponse struct {
	Verified bool
}

// ResetPasswordRequest is the input for the ResetPassword use case.
type ResetPasswordRequest struct {
	UserID      int64
	NewPassword string
	SignKey     string
	IP          string
	RequestID   string
}

// ResetPasswordResponse is the output for the ResetPassword use case.
type ResetPasswordResponse struct {
	Status bool
	UUID   string
}

// ForgotPasswordRequest is the input for ForgotPassword use case.
type ForgotPasswordRequest struct {
	Email     string
	RequestID string
}

// ForgotPasswordResponse contains the reset token for the client to use.
type ForgotPasswordResponse struct {
	ResetToken string
	UserID     int64
}
