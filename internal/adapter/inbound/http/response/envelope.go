package response

import (
	"github.com/gofiber/fiber/v2"

	"auth_service_tryon/internal/domain"
)

// Envelope is the standard API response wrapper.
type Envelope struct {
	Code        int         `json:"code"`
	Success     bool        `json:"success"`
	Message     string      `json:"message"`
	Data        interface{} `json:"data,omitempty"`
	HasNext     bool        `json:"hasNext"`
	HasPrevious bool        `json:"hasPrevious"`
}

func OK(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(Envelope{Code: 200, Success: true, Message: "success", Data: data})
}

func Created(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(Envelope{Code: 201, Success: true, Message: "created", Data: data})
}

func Error(c *fiber.Ctx, err error) error {
	code, msg := mapError(err)
	return c.Status(code).JSON(Envelope{Code: code, Success: false, Message: msg})
}

func BadRequest(c *fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusBadRequest).JSON(Envelope{Code: 400, Success: false, Message: msg})
}

func Unauthorized(c *fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(Envelope{Code: 401, Success: false, Message: msg})
}

func mapError(err error) (int, string) {
	switch err {
	case domain.ErrInvalidUserID:
		return fiber.StatusBadRequest, "invalid user id"
	case domain.ErrInvalidPhone:
		return fiber.StatusBadRequest, "invalid phone number format"
	case domain.ErrUserNotFound:
		return fiber.StatusNotFound, "user not found"
	case domain.ErrAccountSuspended:
		return fiber.StatusForbidden, "account is suspended"
	case domain.ErrAccountDeleted:
		return fiber.StatusForbidden, "account has been deleted"
	case domain.ErrSignKeyInvalid:
		return fiber.StatusBadRequest, "sign key is invalid or expired"
	case domain.ErrSignKeyUserMismatch:
		return fiber.StatusForbidden, "sign key does not belong to this user"
	case domain.ErrRateLimitExceeded:
		return fiber.StatusTooManyRequests, "rate limit exceeded"
	case domain.ErrPasswordEmpty:
		return fiber.StatusBadRequest, "password must not be empty"
	case domain.ErrInvalidCredentials:
		return fiber.StatusUnauthorized, "phone or password is incorrect"
	case domain.ErrAccountNotVerified:
		return fiber.StatusForbidden, "account phone is not verified"
	case domain.ErrDeviceIDRequired:
		return fiber.StatusBadRequest, "device_id is required"
	case domain.ErrOAuthTokenInvalid:
		return fiber.StatusUnauthorized, "oauth token is invalid or expired"
	case domain.ErrOAuthAudienceMismatch:
		return fiber.StatusUnauthorized, "oauth token audience does not match client id"
	case domain.ErrOAuthProviderUnsupported:
		return fiber.StatusBadRequest, "oauth provider is not supported"
	case domain.ErrEmailAlreadyTaken:
		return fiber.StatusConflict, "email is already registered"
	case domain.ErrSessionNotFound:
		return fiber.StatusNotFound, "session not found"
	default:
		return fiber.StatusInternalServerError, "internal server error"
	}
}
