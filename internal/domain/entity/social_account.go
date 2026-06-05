package entity

import "time"

// SocialAccount represents a linked OAuth provider account.
// Never add DB tags or infrastructure imports here.
type SocialAccount struct {
	id                int64
	userID            int64
	providerName      string
	providerUserID    string
	socialEmail       string
	socialDisplayName string
	accessToken       string
	createdAt         time.Time
	updatedAt         time.Time
}

// NewSocialAccount creates a SocialAccount for a new link (no DB ID yet).
func NewSocialAccount(userID int64, providerName, providerUserID, socialEmail, socialDisplayName, accessToken string) *SocialAccount {
	now := time.Now().UTC()
	return &SocialAccount{
		userID:            userID,
		providerName:      providerName,
		providerUserID:    providerUserID,
		socialEmail:       socialEmail,
		socialDisplayName: socialDisplayName,
		accessToken:       accessToken,
		createdAt:         now,
		updatedAt:         now,
	}
}

// ReconstituteSocialAccount rebuilds from persistence.
func ReconstituteSocialAccount(id, userID int64, providerName, providerUserID, socialEmail, socialDisplayName, accessToken string, createdAt, updatedAt time.Time) *SocialAccount {
	return &SocialAccount{
		id:                id,
		userID:            userID,
		providerName:      providerName,
		providerUserID:    providerUserID,
		socialEmail:       socialEmail,
		socialDisplayName: socialDisplayName,
		accessToken:       accessToken,
		createdAt:         createdAt,
		updatedAt:         updatedAt,
	}
}

func (s *SocialAccount) ID() int64                 { return s.id }
func (s *SocialAccount) UserID() int64             { return s.userID }
func (s *SocialAccount) ProviderName() string      { return s.providerName }
func (s *SocialAccount) ProviderUserID() string    { return s.providerUserID }
func (s *SocialAccount) SocialEmail() string       { return s.socialEmail }
func (s *SocialAccount) SocialDisplayName() string { return s.socialDisplayName }
func (s *SocialAccount) AccessToken() string       { return s.accessToken }
func (s *SocialAccount) CreatedAt() time.Time      { return s.createdAt }
func (s *SocialAccount) UpdatedAt() time.Time      { return s.updatedAt }

// UpdateToken updates the access token.
func (s *SocialAccount) UpdateToken(newToken string) {
	s.accessToken = newToken
	s.updatedAt = time.Now().UTC()
}

// UpdateDisplayNameIfEmpty sets display name only if currently empty.
func (s *SocialAccount) UpdateDisplayNameIfEmpty(name string) {
	if s.socialDisplayName == "" && name != "" {
		s.socialDisplayName = name
		s.updatedAt = time.Now().UTC()
	}
}
