package valueobject_test

import (
	"testing"

	"auth_service_tryon/internal/domain/valueobject"
)

func TestNormalizePhone_Vietnamese0Prefix(t *testing.T) {
	got, err := valueobject.NormalizePhone("0987654321")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "84987654321" {
		t.Fatalf("expected 84987654321, got %s", got)
	}
}

func TestNormalizePhone_Already84Prefix(t *testing.T) {
	got, err := valueobject.NormalizePhone("84987654321")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "84987654321" {
		t.Fatalf("expected 84987654321, got %s", got)
	}
}

func TestNormalizePhone_InvalidFormat(t *testing.T) {
	_, err := valueobject.NormalizePhone("12345")
	if err == nil {
		t.Fatal("expected error for invalid phone")
	}
}

func TestNormalizePhone_EmptyString(t *testing.T) {
	_, err := valueobject.NormalizePhone("")
	if err == nil {
		t.Fatal("expected error for empty phone")
	}
}
