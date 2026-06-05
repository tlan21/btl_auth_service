package logger

import (
	"fmt"
	"strings"

	"github.com/sirupsen/logrus"
)

// Logger wraps logrus with auth service conventions.
// Rule #7: every log must have request_id and step.
// Rule #8: never log passwords, full OTP, full token, sign_key, or secrets.
// Rule #13: format "FunctionName: error message"
type Logger struct {
	lg *logrus.Logger
}

// New creates a new Logger instance with stdout output and timestamp.
func New() *Logger {
	lg := logrus.New()
	lg.SetFormatter(&logrus.JSONFormatter{})
	return &Logger{lg: lg}
}

// Info logs an info message with function name, step, and request ID.
// Fields are passed as alternating key-value pairs.
func (l *Logger) Info(fn, step, requestID string, fields ...interface{}) {
	entry := l.lg.WithFields(logrus.Fields{
		"fn":         fn,
		"step":       step,
		"request_id": requestID,
	})

	// Add optional fields as key-value pairs
	for i := 0; i+1 < len(fields); i += 2 {
		if k, ok := fields[i].(string); ok {
			entry = entry.WithField(k, fields[i+1])
		}
	}
	entry.Info("")
}

// Error logs an error message with function name and optional fields.
// Message format: "FunctionName: error message"
func (l *Logger) Error(fn, msg string, fields ...interface{}) {
	entry := l.lg.WithField("fn", fn)

	// Add optional fields as key-value pairs
	for i := 0; i+1 < len(fields); i += 2 {
		if k, ok := fields[i].(string); ok {
			entry = entry.WithField(k, fields[i+1])
		}
	}
	entry.Error(fmt.Sprintf("%s: %s", fn, msg))
}

// Warn logs a warning message with function name, step, and optional fields.
func (l *Logger) Warn(fn, step string, fields ...interface{}) {
	entry := l.lg.WithFields(logrus.Fields{
		"fn":   fn,
		"step": step,
	})

	// Add optional fields as key-value pairs
	for i := 0; i+1 < len(fields); i += 2 {
		if k, ok := fields[i].(string); ok {
			entry = entry.WithField(k, fields[i+1])
		}
	}
	entry.Warn("")
}

// MaskPhone masks all but the last 4 digits of a phone number.
// Example: 84987654321 → 8498765****
func MaskPhone(phone string) string {
	if len(phone) <= 4 {
		return "****"
	}
	return phone[:len(phone)-4] + "****"
}

// MaskToken masks all but the first 10 and last 4 characters of a token.
// Example: eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9... → eyJhbGciOi...1234
func MaskToken(token string) string {
	if len(token) <= 14 {
		return "****"
	}
	return token[:10] + "..." + token[len(token)-4:]
}

// MaskOTP masks all but the last 3 digits of an OTP.
// Example: 123456 → ***456
func MaskOTP(otp string) string {
	if len(otp) <= 3 {
		return "***"
	}
	return "***" + otp[len(otp)-3:]
}

// MaskEmail masks the local part of an email, keeping first 3 chars and domain.
// Example: "superadmin@example.com" → "sup***@example.com"
func MaskEmail(email string) string {
	at := strings.Index(email, "@")
	if at <= 0 {
		return "***"
	}
	local := email[:at]
	domain := email[at:]
	if len(local) <= 3 {
		return "***" + domain
	}
	return local[:3] + "***" + domain
}
