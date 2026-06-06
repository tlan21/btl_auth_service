package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	"auth_service_tryon/pkg/logger"
)

// ForgotPassword generates a reset_token bound to the user (no email sending).
// Client receives the token directly and uses it with the reset-password endpoint.
type ForgotPassword struct {
	userRepo    outbound.UserRepository
	signKeyRepo outbound.SignKeyRepository
	log         *logger.Logger
}

func NewForgotPassword(
	userRepo outbound.UserRepository,
	signKeyRepo outbound.SignKeyRepository,
	log *logger.Logger,
) *ForgotPassword {
	return &ForgotPassword{userRepo: userRepo, signKeyRepo: signKeyRepo, log: log}
}

func (uc *ForgotPassword) Execute(ctx context.Context, req dto.ForgotPasswordRequest) (*dto.ForgotPasswordResponse, error) {
	const fn = "ForgotPassword.Execute"

	user, err := uc.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			// Silent no-op — don't leak whether email exists (anti-enumeration)
			return &dto.ForgotPasswordResponse{}, nil
		}
		return nil, err
	}

	if err := user.CanLogin(); err != nil {
		return nil, err
	}

	resetToken := uuid.NewString()
	if err := uc.signKeyRepo.Save(ctx, user.ID(), resetToken, 10*time.Minute); err != nil {
		uc.log.Error(fn, "save reset token failed", "user_id", user.ID())
		return nil, err
	}

	uc.log.Info(fn, "reset_token_issued", req.RequestID, "user_id", user.ID())

	return &dto.ForgotPasswordResponse{
		ResetToken: resetToken,
		UserID:     user.ID(),
	}, nil
}
