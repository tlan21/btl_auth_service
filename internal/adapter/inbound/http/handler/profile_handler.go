package handler

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"auth_service_tryon/internal/adapter/inbound/http/middleware"
	"auth_service_tryon/internal/adapter/inbound/http/response"
	"auth_service_tryon/internal/usecase/dto"
)

type getUserProfileUC interface {
	Execute(ctx context.Context, req dto.GetUserProfileRequest) (*dto.GetUserProfileResponse, error)
}

type updateProfileUC interface {
	Execute(ctx context.Context, req dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error)
}

// ProfileHandler handles authenticated user profile endpoints.
type ProfileHandler struct {
	getUserProfileUC getUserProfileUC
	updateProfileUC  updateProfileUC
}

func NewProfileHandler(getUserProfileUC getUserProfileUC, updateProfileUC updateProfileUC) *ProfileHandler {
	return &ProfileHandler{getUserProfileUC: getUserProfileUC, updateProfileUC: updateProfileUC}
}

// GetMyProfile handles GET /api/v1/profile.
func (h *ProfileHandler) GetMyProfile(c *fiber.Ctx) error {
	userID, ok := c.Locals(middleware.UserIDKey).(int64)
	if !ok || userID <= 0 {
		return response.Unauthorized(c, "missing authenticated user context")
	}
	phone, _ := c.Locals(middleware.UserPhoneKey).(string)

	result, err := h.getUserProfileUC.Execute(c.UserContext(), dto.GetUserProfileRequest{
		UserID:    userID,
		Phone:     phone,
		RequestID: middleware.GetRequestID(c),
	})
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, result)
}

// UpdateMyProfile handles PUT /api/v1/profile.
func (h *ProfileHandler) UpdateMyProfile(c *fiber.Ctx) error {
	userID, ok := c.Locals(middleware.UserIDKey).(int64)
	if !ok || userID <= 0 {
		return response.Unauthorized(c, "missing authenticated user context")
	}

	var body struct {
		FullName string `json:"full_name"`
		Email    string `json:"email"`
		Address  string `json:"address"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	result, err := h.updateProfileUC.Execute(c.UserContext(), dto.UpdateProfileRequest{
		UserID:    userID,
		FullName:  body.FullName,
		Email:     body.Email,
		Address:   body.Address,
		RequestID: middleware.GetRequestID(c),
	})
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, result)
}
