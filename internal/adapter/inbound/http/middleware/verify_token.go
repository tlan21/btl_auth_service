package middleware

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"

	"auth_service_tryon/internal/adapter/inbound/http/response"
	"auth_service_tryon/internal/port/outbound"
	pkgjwt "auth_service_tryon/pkg/jwt"
)

const (
	UserIDKey    = "user_id"
	UserUUIDKey  = "user_uuid"
	UserPhoneKey = "user_phone"
	AccessJTIKey = "access_jti"
)

// VerifyToken returns a Fiber middleware that:
// 1. Validates the RS256 access token signature
// 2. Checks Redis to ensure the token has not been revoked (rule: immediate revocation)
func VerifyToken(tokenMgr *pkgjwt.TokenManager, tokenRepo outbound.TokenRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
	fmt.Println("Initializing VerifyToken middleware with RS256 and Redis revocation check")

		auth := c.Get("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			return response.Unauthorized(c, "missing or invalid authorization header")
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		// 1. Verify RS256 signature and expiry
		claims, err := tokenMgr.ParseAccessToken(tokenStr)
		if err != nil {
			return response.Unauthorized(c, "invalid or expired token")
		}

		jti := claims.RegisteredClaims.ID

		// 2. Check Redis for revocation — ensures logout/replay revocation takes effect immediately
		payload, err := tokenRepo.Get(c.Context(), jti)
		if err != nil || payload == nil || payload.Revoked {
			return response.Unauthorized(c, "token has been revoked")
		}

		c.Locals(UserIDKey, claims.UserID)
		c.Locals(UserUUIDKey, claims.UUID)
		c.Locals(UserPhoneKey, claims.Phone)
		c.Locals(AccessJTIKey, jti)
		return c.Next()
	}
}
