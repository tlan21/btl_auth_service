package entity_test

import (
	"testing"
	"time"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/domain/entity"
	"auth_service_tryon/internal/domain/valueobject"
)

func TestCanLogin_ActiveUser(t *testing.T) {
	u := entity.Reconstitute(1, "uuid", "84987654321", "hash", nil, "Name", "", true,
		valueobject.StatusActive, time.Now(), time.Now())
	if err := u.CanLogin(); err != nil {
		t.Fatalf("active user should be able to login: %v", err)
	}
}

func TestCanLogin_SuspendedUser(t *testing.T) {
	u := entity.Reconstitute(1, "uuid", "84987654321", "hash", nil, "Name", "", true,
		valueobject.StatusSuspended, time.Now(), time.Now())
	if err := u.CanLogin(); err != domain.ErrAccountSuspended {
		t.Fatalf("expected ErrAccountSuspended, got %v", err)
	}
}
