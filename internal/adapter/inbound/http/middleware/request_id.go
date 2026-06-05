package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const RequestIDKey = "request_id"

// RequestID injects a unique request_id into every request context (rule #7).
func RequestID(c *fiber.Ctx) error {
	rid := c.Get("X-Request-ID")
	if rid == "" {
		rid = uuid.NewString()
	}
	c.Set("X-Request-ID", rid)
	c.Locals(RequestIDKey, rid)
	return c.Next()
}

// GetRequestID extracts the request_id from the Fiber context locals.
func GetRequestID(c *fiber.Ctx) string {
	if v, ok := c.Locals(RequestIDKey).(string); ok {
		return v
	}
	return ""
}
