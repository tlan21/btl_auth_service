package dto

// UpdateProfileRequest is the input for the UpdateProfile use case.
type UpdateProfileRequest struct {
	UserID    int64
	FullName  string
	Email     string
	Address   string
	RequestID string
}

// UpdateProfileResponse is returned after a successful profile update.
type UpdateProfileResponse struct {
	UserID   int64   `json:"user_id"`
	UUID     string  `json:"uuid"`
	FullName string  `json:"full_name"`
	Email    *string `json:"email,omitempty"`
	Address  string  `json:"address"`
}

// GetUserProfileRequest is the input for the GetUserProfile use case.
type GetUserProfileRequest struct {
	UserID    int64
	Phone     string
	RequestID string
}

// GetUserProfileResponse is the safe public user profile returned by the API.
type GetUserProfileResponse struct {
	UserID        int64   `json:"user_id"`
	UUID          string  `json:"uuid"`
	Phone         string  `json:"phone"`
	Email         *string `json:"email,omitempty"`
	FullName      string  `json:"full_name"`
	Address       string  `json:"address"`
	PhoneVerified bool    `json:"phone_verified"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}
