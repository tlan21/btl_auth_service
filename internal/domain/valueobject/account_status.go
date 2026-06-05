package valueobject

type AccountStatus string

const (
	StatusPendingVerification AccountStatus = "pending_verification"
	StatusActive              AccountStatus = "active"
	StatusSuspended           AccountStatus = "suspended"
	StatusDeleted             AccountStatus = "deleted"
)

// IsValid checks if the AccountStatus is one of the valid values.
func (s AccountStatus) IsValid() bool {
	switch s {
	case StatusPendingVerification, StatusActive, StatusSuspended, StatusDeleted:
		return true
	}
	return false
}
