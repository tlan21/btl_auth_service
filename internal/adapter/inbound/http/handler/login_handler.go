package handler

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"auth_service_tryon/internal/adapter/inbound/http/middleware"
	"auth_service_tryon/internal/adapter/inbound/http/response"
	"auth_service_tryon/internal/usecase/dto"
)

type loginPasswordUC interface {
	Execute(ctx context.Context, req dto.LoginPasswordRequest) (*dto.LoginResponse, error)
}

type refreshTokenUC interface {
	Execute(ctx context.Context, req dto.RefreshTokenRequest) (*dto.LoginResponse, error)
}

type logoutUC interface {
	Execute(ctx context.Context, req dto.LogoutRequest) (string, error)
}

type loginOAuthUC interface {
	Execute(ctx context.Context, req dto.LoginOAuthRequest) (*dto.LoginResponse, error)
}

// LoginHandler handles login, token refresh, and logout endpoints.
type LoginHandler struct {
	loginUC      loginPasswordUC
	loginOAuthUC loginOAuthUC
	refreshUC    refreshTokenUC
	logoutUC     logoutUC
}

func NewLoginHandler(
	loginUC loginPasswordUC,
	loginOAuthUC loginOAuthUC,
	refreshUC refreshTokenUC,
	logoutUC logoutUC,
) *LoginHandler {
	return &LoginHandler{
		loginUC:      loginUC,
		loginOAuthUC: loginOAuthUC,
		refreshUC:    refreshUC,
		logoutUC:     logoutUC,
	}
}

type loginRequest struct {
	Metadata struct {
		DeviceID   string `json:"device_id"`
		DeviceOS   string `json:"device_os"`
		DeviceName string `json:"device_name"`
		OSVersion  string `json:"os_version"`
		AppVersion string `json:"app_version"`
	} `json:"metadata"`
	Username string `json:"username"` // per spec: field name is "username"
	Password string `json:"password"`
}

// Login handles POST /api/v2/login
func (h *LoginHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	result, err := h.loginUC.Execute(c.UserContext(), dto.LoginPasswordRequest{
		Identifier: req.Username,
		Password:   req.Password,
		Metadata: dto.DeviceMetadata{
			DeviceID:   req.Metadata.DeviceID,
			DeviceOS:   req.Metadata.DeviceOS,
			DeviceName: req.Metadata.DeviceName,
			OSVersion:  req.Metadata.OSVersion,
			AppVersion: req.Metadata.AppVersion,
		},
		UserAgent: c.Get("User-Agent"),
	})
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, result)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// RefreshToken handles POST /api/v2/token/refresh
func (h *LoginHandler) RefreshToken(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	result, err := h.refreshUC.Execute(c.UserContext(), dto.RefreshTokenRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, result)
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"` // full JWT — UC parses internally
}

// Logout handles POST /api/v2/logout (requires VerifyToken middleware)
func (h *LoginHandler) Logout(c *fiber.Ctx) error {
	var req logoutRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	userID, _ := c.Locals(middleware.UserIDKey).(int64)
	phone, _ := c.Locals(middleware.UserPhoneKey).(string)
	accessJTI, _ := c.Locals(middleware.AccessJTIKey).(string)

	subject, err := h.logoutUC.Execute(c.UserContext(), dto.LogoutRequest{
		RefreshToken: req.RefreshToken,
		AccessJTI:    accessJTI,
		UserID:       userID,
		Subject:      phone,
	})
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, subject)
}

type loginOAuthRequest struct {
	Metadata struct {
		DeviceID   string `json:"device_id"`
		DeviceOS   string `json:"device_os"`
		DeviceName string `json:"device_name"`
		OSVersion  string `json:"os_version"`
		AppVersion string `json:"app_version"`
	} `json:"metadata"`
	ProviderName        string `json:"provider_name"`
	ProviderAccessToken string `json:"provider_access_token"`
	ProviderTokenType   string `json:"provider_token_type"`
}

// LoginOAuth handles POST /api/v1/login/oauth
func (h *LoginHandler) LoginOAuth(c *fiber.Ctx) error {
	var req loginOAuthRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	result, err := h.loginOAuthUC.Execute(c.UserContext(), dto.LoginOAuthRequest{
		ProviderName:        req.ProviderName,
		ProviderAccessToken: req.ProviderAccessToken,
		ProviderTokenType:   req.ProviderTokenType,
		Metadata: dto.DeviceMetadata{
			DeviceID:   req.Metadata.DeviceID,
			DeviceOS:   req.Metadata.DeviceOS,
			DeviceName: req.Metadata.DeviceName,
			OSVersion:  req.Metadata.OSVersion,
			AppVersion: req.Metadata.AppVersion,
		},
		UserAgent: c.Get("User-Agent"),
	})
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, result)
}
