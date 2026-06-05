package jwt

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// AccessTokenClaims carries identity claims for an access token (RS256).
type AccessTokenClaims struct {
	UserID   int64  `json:"id"`
	UUID     string `json:"uuid"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Sub      string `json:"sub"` // = UUID
	DeviceID string `json:"device_id"`
	JTIRF    string `json:"jti_rf"` // linked refresh token JTI
	Type     string `json:"type"`   // "access"
	jwt.RegisteredClaims
}

// RefreshTokenClaims carries claims for a refresh token.
type RefreshTokenClaims struct {
	UserID int64  `json:"id"`
	UUID   string `json:"uuid"`
	Phone  string `json:"phone"`
	Type   string `json:"type"` // "refresh"
	jwt.RegisteredClaims
}

// TokenPair holds a signed access + refresh token pair.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	AccessJTI    string
	RefreshJTI   string
	AccessExp    time.Time
	RefreshExp   time.Time
}

// GeneratePairInput is the input for GeneratePair.
type GeneratePairInput struct {
	UserID   int64
	UUID     string
	Phone    string
	Email    string
	DeviceID string
}

// TokenManager signs and verifies RS256 JWTs.
// Private key is held only by auth service; other services verify using public key only.
type TokenManager struct {
	privateKey      *rsa.PrivateKey
	publicKey       *rsa.PublicKey
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

const (
	DefaultAccessTTL  = 15 * time.Minute
	DefaultRefreshTTL = 7 * 24 * time.Hour
)

// NewWithConfig loads RSA keys and sets TTLs from config.
func NewWithConfig(privateKeyPath, publicKeyPath string, accessTTL, refreshTTL time.Duration) (*TokenManager, error) {
	privBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}
	privKey, err := jwt.ParseRSAPrivateKeyFromPEM(privBytes)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	pubBytes, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("read public key: %w", err)
	}
	pubKey, err := jwt.ParseRSAPublicKeyFromPEM(pubBytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}

	if accessTTL <= 0 {
		accessTTL = DefaultAccessTTL
	}
	if refreshTTL <= 0 {
		refreshTTL = DefaultRefreshTTL
	}

	return &TokenManager{
		privateKey:      privKey,
		publicKey:       pubKey,
		accessTokenTTL:  accessTTL,
		refreshTokenTTL: refreshTTL,
	}, nil
}

// GeneratePair creates a signed RS256 access + refresh token pair.
func (tm *TokenManager) GeneratePair(in GeneratePairInput) (*TokenPair, error) {
	now := time.Now().UTC()

	rfJTI := uuid.NewString()
	rfExp := now.Add(tm.refreshTokenTTL)
	refreshClaims := RefreshTokenClaims{
		UserID: in.UserID,
		UUID:   in.UUID,
		Phone:  in.Phone,
		Type:   "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        rfJTI,
			Subject:   in.UUID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(rfExp),
		},
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims).SignedString(tm.privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	atJTI := uuid.NewString()
	atExp := now.Add(tm.accessTokenTTL)
	accessClaims := AccessTokenClaims{
		UserID:   in.UserID,
		UUID:     in.UUID,
		Phone:    in.Phone,
		Email:    in.Email,
		Sub:      in.UUID,
		DeviceID: in.DeviceID,
		JTIRF:    rfJTI,
		Type:     "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        atJTI,
			Subject:   in.UUID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(atExp),
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims).SignedString(tm.privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		AccessJTI:    atJTI,
		RefreshJTI:   rfJTI,
		AccessExp:    atExp,
		RefreshExp:   rfExp,
	}, nil
}

// ParseRefreshToken validates a refresh token and returns its claims.
func (tm *TokenManager) ParseRefreshToken(tokenStr string) (*RefreshTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &RefreshTokenClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return tm.publicKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse refresh token: %w", err)
	}
	claims, ok := token.Claims.(*RefreshTokenClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid refresh token claims")
	}
	if claims.Type != "refresh" {
		return nil, errors.New("token type mismatch: expected refresh")
	}
	return claims, nil
}

// ParseAccessToken validates an access token and returns its claims.
func (tm *TokenManager) ParseAccessToken(tokenStr string) (*AccessTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &AccessTokenClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return tm.publicKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}
	claims, ok := token.Claims.(*AccessTokenClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid access token claims")
	}
	if claims.Type != "access" {
		return nil, errors.New("token type mismatch: expected access")
	}
	return claims, nil
}
