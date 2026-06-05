package crypto_test

import (
	"testing"

	"auth_service_tryon/pkg/crypto"
)

func TestHashPassword_ReturnsNonEmptyHash(t *testing.T) {
	hash, err := crypto.HashPassword("mypassword123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
}

func TestComparePassword_CorrectPassword(t *testing.T) {
	hash, _ := crypto.HashPassword("mypassword123")
	if !crypto.ComparePassword(hash, "mypassword123") {
		t.Fatal("expected password to match")
	}
}

func TestComparePassword_WrongPassword(t *testing.T) {
	hash, _ := crypto.HashPassword("mypassword123")
	if crypto.ComparePassword(hash, "wrongpassword") {
		t.Fatal("expected password not to match")
	}
}

func TestGenerateRandomPassword_Length16(t *testing.T) {
	p, err := crypto.GenerateRandomPassword()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p) != 16 {
		t.Fatalf("expected length 16, got %d", len(p))
	}
}
