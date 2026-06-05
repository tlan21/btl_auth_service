package handler

import (
	"github.com/gofiber/fiber/v2"

	"auth_service_tryon/internal/adapter/inbound/http/middleware"
	"auth_service_tryon/internal/adapter/inbound/http/response"
	"auth_service_tryon/internal/usecase"
	"auth_service_tryon/internal/usecase/dto"
)

// RegisterHandler handles email+password registration requests.
type RegisterHandler struct {
	register *usecase.Register
}

// NewRegisterHandler creates a new RegisterHandler.
func NewRegisterHandler(uc *usecase.Register) *RegisterHandler {
	return &RegisterHandler{register: uc}
}

type registerRequest struct {
	Metadata struct {
		DeviceID   string `json:"device_id"`
		DeviceOS   string `json:"device_os"`
		DeviceName string `json:"device_name"`
	} `json:"metadata"`
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

// Register handles POST /api/v1/register — creates account and returns JWT tokens immediately.
func (h *RegisterHandler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	resp, err := h.register.Execute(c.UserContext(), dto.RegisterRequest{
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
		Metadata: dto.DeviceMetadata{
			DeviceID:   req.Metadata.DeviceID,
			DeviceOS:   req.Metadata.DeviceOS,
			DeviceName: req.Metadata.DeviceName,
		},
		UserAgent: c.Get("User-Agent"),
		RequestID: middleware.GetRequestID(c),
	})
	if err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, fiber.Map{
		"access_token":  resp.AccessToken,
		"refresh_token": resp.RefreshToken,
		"user_id":       resp.UserID,
		"uuid":          resp.UUID,
	})
}
