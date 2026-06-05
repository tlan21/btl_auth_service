package usecase

import (
	"context"
	"fmt"
	"time"

	"auth_service_tryon/internal/domain"
	outbound "auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	"auth_service_tryon/pkg/crypto"
	"auth_service_tryon/pkg/logger"
)

// ResetPassword allows a user to set a new password after sign_key verification.
// Requires a valid sign_key bound to the user_id (rule #17).
// Rate limited per IP (rule #18).
type ResetPassword struct {
	userRepo    outbound.UserRepository
	cacheRepo   outbound.CacheRepository
	signKeyRepo outbound.SignKeyRepository
	tokenRepo   outbound.TokenRepository
	sessionRepo outbound.SessionDeviceRepository
	rateLimiter outbound.RateLimiter
	log         *logger.Logger
	rateLimit   int
}

// NewResetPassword constructs the ResetPassword use case.
func NewResetPassword(
	userRepo outbound.UserRepository,
	cacheRepo outbound.CacheRepository,
	signKeyRepo outbound.SignKeyRepository,
	tokenRepo outbound.TokenRepository,
	sessionRepo outbound.SessionDeviceRepository,
	rateLimiter outbound.RateLimiter,
	log *logger.Logger,
	rateLimit int,
) *ResetPassword {
	return &ResetPassword{
		userRepo:    userRepo,
		cacheRepo:   cacheRepo,
		signKeyRepo: signKeyRepo,
		tokenRepo:   tokenRepo,
		sessionRepo: sessionRepo,
		rateLimiter: rateLimiter,
		log:         log,
		rateLimit:   rateLimit,
	}
}

// Execute runs the ResetPassword use case.
func (uc *ResetPassword) Execute(ctx context.Context, req dto.ResetPasswordRequest) (*dto.ResetPasswordResponse, error) {
	const fn = "ResetPassword.Execute"

	if req.NewPassword == "" {
		return nil, domain.ErrPasswordEmpty
	}

	// Rate limit: max attempts/IP/15min (rule #18)
	rateKey := fmt.Sprintf("reset_rate:%s", req.IP)
	if _, err := uc.rateLimiter.Increment(ctx, rateKey, uc.rateLimit, 15*time.Minute); err != nil {
		return nil, domain.ErrRateLimitExceeded
	}

	// Validate sign_key bound to this user_id (rule #17)
	valid, err := uc.signKeyRepo.Validate(ctx, req.UserID, req.SignKey)
	if err != nil || !valid {
		return nil, domain.ErrSignKeyInvalid
	}

	// Get user
	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, err
	}

	// Hash new password
	hash, err := crypto.HashPassword(req.NewPassword)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to hash password: %w", fn, err)
	}

	// Persist new password and mark phone as verified (rule #9: DB first)
	if err := uc.userRepo.UpdatePassword(ctx, user.ID(), hash, true); err != nil {
		uc.log.Error(fn, fmt.Sprintf("update password failed: %v", err), "request_id", req.RequestID)
		return nil, err
	}

	// Delete sign_key (one-time use)
	_ = uc.signKeyRepo.Delete(ctx, req.UserID)

	// Revoke all existing tokens/sessions so the user must log in again on every device.
	if err := uc.tokenRepo.RevokeAllByUserID(ctx, req.UserID); err != nil {
		return nil, err
	}
	if err := uc.sessionRepo.RevokeAllByUserID(ctx, req.UserID); err != nil {
		return nil, err
	}

	// Invalidate cache so next read picks fresh data (rule #9)
	_ = uc.cacheRepo.InvalidateUser(ctx, user.Phone())

	uc.log.Info(fn, "password_reset", req.RequestID, "user_id", req.UserID)
	return &dto.ResetPasswordResponse{Status: true, UUID: user.UUID()}, nil
}
