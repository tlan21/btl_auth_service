package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("config: no .env file found, using OS environment variables")
	}
}

type Config struct {
	PostgresURL            string
	RedisURL               string
	RedisTokenURL          string
	ResetPasswordRateLimit int
	AccessTokenTTL         time.Duration
	RefreshTokenTTL        time.Duration
	UserActiveSessionLimit int
	Port                   string
	PrivateKeyPath         string
	PublicKeyPath          string
	// CORS
	CORSAllowedOrigins string
	CORSAllowedHeaders string
	CORSMaxAge         int
	// OAuth providers
	GoogleClientIDs []string // GOOGLE_CLIENT_IDS (comma-separated)
}

func Load() *Config {
	return &Config{
		PostgresURL:            getEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/auth_tryon?sslmode=disable"),
		RedisURL:               getEnv("REDIS_URL", "redis://localhost:6379"),
		RedisTokenURL:          getEnv("REDIS_TOKEN_URL", "redis://localhost:6380"),
		ResetPasswordRateLimit: getEnvInt("RESET_PASSWORD_RATE_LIMIT", 3),
		AccessTokenTTL:         time.Duration(getEnvInt("ACCESS_TOKEN_TTL_SECONDS", 900)) * time.Second,
		RefreshTokenTTL:        time.Duration(getEnvInt("REFRESH_TOKEN_TTL_SECONDS", 604800)) * time.Second,
		UserActiveSessionLimit: getEnvInt("USER_ACTIVE_SESSION_LIMIT", 5),
		Port:                   getEnv("PORT", "8080"),
		PrivateKeyPath:         getEnv("PRIVATE_KEY_PATH", "config/keys/private.pem"),
		PublicKeyPath:          getEnv("PUBLIC_KEY_PATH", "config/keys/public.pem"),
		CORSAllowedOrigins:     getEnv("CORS_ALLOWED_ORIGINS", "*"),
		CORSAllowedHeaders:     getEnv("CORS_ALLOWED_HEADERS", "Origin,Content-Type,Authorization,X-Request-ID"),
		CORSMaxAge:             getEnvInt("CORS_MAX_AGE_SECONDS", 86400),
		GoogleClientIDs:        splitAndFilter(getEnv("GOOGLE_CLIENT_IDS", "")),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func splitAndFilter(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			result = append(result, p)
		}
	}
	return result
}
