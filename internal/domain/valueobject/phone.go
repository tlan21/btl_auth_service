package valueobject

import (
	"fmt"
	"regexp"
	"strings"
)

// phoneRegex matches Vietnamese phone numbers: 0[35789]xxxxxxxx or 84[35789]xxxxxxxx
var phoneRegex = regexp.MustCompile(`^(84|0[35789])[0-9]{8,9}$`)

// NormalizePhone validates and normalizes a Vietnamese phone number to 84xxxxxxxxx format.
// It accepts:
//   - Phone with 0 prefix: "0987654321" → "84987654321"
//   - Phone with 84 prefix: "84987654321" → "84987654321"
//
// Returns error if phone is empty or in invalid format.
func NormalizePhone(phone string) (string, error) {
	phone = strings.TrimSpace(phone)
	if !phoneRegex.MatchString(phone) {
		return "", fmt.Errorf("invalid phone number format: %s", phone)
	}
	if strings.HasPrefix(phone, "0") {
		phone = "84" + phone[1:]
	}
	return phone, nil
}
