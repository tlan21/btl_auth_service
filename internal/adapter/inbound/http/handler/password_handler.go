package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"auth_service_tryon/internal/adapter/inbound/http/middleware"
	"auth_service_tryon/internal/adapter/inbound/http/response"
	"auth_service_tryon/internal/usecase"
	"auth_service_tryon/internal/usecase/dto"
)

// PasswordHandler handles forgot-password and reset-password requests.
type PasswordHandler struct {
	forgotPassword *usecase.ForgotPassword
	resetPassword  *usecase.ResetPassword
}

// NewPasswordHandler creates a new PasswordHandler.
func NewPasswordHandler(forgotPassword *usecase.ForgotPassword, resetPassword *usecase.ResetPassword) *PasswordHandler {
	return &PasswordHandler{forgotPassword: forgotPassword, resetPassword: resetPassword}
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

// ForgotPassword handles POST /api/v1/forgot-password.
// Returns a reset_token directly (no email sending — demo mode).
func (h *PasswordHandler) ForgotPassword(c *fiber.Ctx) error {
	var req forgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	resp, err := h.forgotPassword.Execute(c.UserContext(), dto.ForgotPasswordRequest{
		Email:     req.Email,
		RequestID: middleware.GetRequestID(c),
	})
	if err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, fiber.Map{
		"reset_token": resp.ResetToken,
		"user_id":     resp.UserID,
	})
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password"`
	SignKey     string `json:"sign_key"`
}

// ResetPassword handles PUT /api/v1/reset-password/:user_id.
func (h *PasswordHandler) ResetPassword(c *fiber.Ctx) error {
	userID, err := strconv.ParseInt(c.Params("user_id"), 10, 64)
	if err != nil {
		return response.BadRequest(c, "invalid user_id")
	}

	var req resetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	resp, err := h.resetPassword.Execute(c.UserContext(), dto.ResetPasswordRequest{
		UserID:      userID,
		NewPassword: req.NewPassword,
		SignKey:     req.SignKey,
		IP:          c.IP(),
		RequestID:   middleware.GetRequestID(c),
	})
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, fiber.Map{"status": resp.Status, "uuid": resp.UUID})
}
