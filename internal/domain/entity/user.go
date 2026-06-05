package entity

import (
	"time"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/domain/valueobject"
	"auth_service_tryon/pkg/crypto"
)

// UserAccount is the core domain entity. All fields are unexported.
// Never add DB tags, JSON tags, or infrastructure imports here.
type UserAccount struct {
	id            int64
	uuid          string
	phone         string
	email         *string
	fullName      string
	address       string
	passwordHash  string
	phoneVerified bool
	status        valueobject.AccountStatus
	createdAt     time.Time
	updatedAt     time.Time
}

// Reconstitute rebuilds a UserAccount from persistence (used by repository adapter).
func Reconstitute(id int64, uid, phone, passwordHash string, email *string, fullName, address string,
	phoneVerified bool, status valueobject.AccountStatus,
	createdAt, updatedAt time.Time) *UserAccount {
	return &UserAccount{
		id: id, uuid: uid, phone: phone, passwordHash: passwordHash,
		email: email, fullName: fullName, address: address,
		phoneVerified: phoneVerified, status: status,
		createdAt: createdAt, updatedAt: updatedAt,
	}
}

func (u *UserAccount) ID() int64                         { return u.id }
func (u *UserAccount) UUID() string                      { return u.uuid }
func (u *UserAccount) Phone() string                     { return u.phone }
func (u *UserAccount) Email() *string                    { return u.email }
func (u *UserAccount) FullName() string                  { return u.fullName }
func (u *UserAccount) Address() string                   { return u.address }
func (u *UserAccount) PasswordHash() string              { return u.passwordHash }
func (u *UserAccount) PhoneVerified() bool               { return u.phoneVerified }
func (u *UserAccount) Status() valueobject.AccountStatus { return u.status }
func (u *UserAccount) CreatedAt() time.Time              { return u.createdAt }
func (u *UserAccount) UpdatedAt() time.Time              { return u.updatedAt }

// CanLogin returns an error if the account is suspended or deleted.
func (u *UserAccount) CanLogin() error {
	switch u.status {
	case valueobject.StatusSuspended:
		return domain.ErrAccountSuspended
	case valueobject.StatusDeleted:
		return domain.ErrAccountDeleted
	}
	return nil
}

// VerifyPassword checks plaintext password against stored hash (constant-time).
func (u *UserAccount) VerifyPassword(raw string) bool {
	return crypto.ComparePassword(u.passwordHash, raw)
}

// SetStatusForTest is a test helper — only for use in _test.go files.
func (u *UserAccount) SetStatusForTest(s string) {
	u.status = valueobject.AccountStatus(s)
}
