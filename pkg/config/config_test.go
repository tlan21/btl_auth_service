package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoad_CORSDefaults(t *testing.T) {
	// Đảm bảo env sạch
	os.Unsetenv("CORS_ALLOWED_ORIGINS")
	os.Unsetenv("CORS_ALLOWED_HEADERS")
	os.Unsetenv("CORS_MAX_AGE_SECONDS")

	cfg := Load()

	assert.Equal(t, "*", cfg.CORSAllowedOrigins, "default CORS_ALLOWED_ORIGINS phải là *")
	assert.Equal(t, "Origin,Content-Type,Authorization,X-Request-ID", cfg.CORSAllowedHeaders)
	assert.Equal(t, 86400, cfg.CORSMaxAge, "default max age phải là 86400 (24h)")
}

func TestLoad_CORSFromEnv(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com,https://api.example.com")
	os.Setenv("CORS_ALLOWED_HEADERS", "Origin,Content-Type,Authorization")
	os.Setenv("CORS_MAX_AGE_SECONDS", "3600")
	defer func() {
		os.Unsetenv("CORS_ALLOWED_ORIGINS")
		os.Unsetenv("CORS_ALLOWED_HEADERS")
		os.Unsetenv("CORS_MAX_AGE_SECONDS")
	}()

	cfg := Load()

	assert.Equal(t, "https://app.example.com,https://api.example.com", cfg.CORSAllowedOrigins)
	assert.Equal(t, "Origin,Content-Type,Authorization", cfg.CORSAllowedHeaders)
	assert.Equal(t, 3600, cfg.CORSMaxAge)
}
