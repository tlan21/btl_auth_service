package usecase

import (
	"context"
	"strings"

	"auth_service_tryon/internal/domain"
	outbound "auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	"auth_service_tryon/pkg/logger"
)

type UpdateProfile struct {
	userRepo  outbound.UserRepository
	cacheRepo outbound.CacheRepository
	log       *logger.Logger
}

func NewUpdateProfile(userRepo outbound.UserRepository, cacheRepo outbound.CacheRepository, log *logger.Logger) *UpdateProfile {
	return &UpdateProfile{userRepo: userRepo, cacheRepo: cacheRepo, log: log}
}

func (uc *UpdateProfile) Execute(ctx context.Context, req dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error) {
	const fn = "UpdateProfile.Execute"

	if req.UserID <= 0 {
		return nil, domain.ErrInvalidUserID
	}

	fullName := strings.TrimSpace(req.FullName)
	email := strings.TrimSpace(req.Email)
	address := strings.TrimSpace(req.Address)

	uc.log.Info(fn, "start", req.RequestID, "user_id", req.UserID)

	if err := uc.userRepo.UpdateProfile(ctx, req.UserID, email, fullName, address); err != nil {
		uc.log.Error(fn, "update failed", "request_id", req.RequestID, "user_id", req.UserID)
		return nil, err
	}

	// Invalidate cache so next GET fetches fresh data from DB
	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		uc.log.Error(fn, "refetch failed", "request_id", req.RequestID, "user_id", req.UserID)
		return nil, err
	}

	if user.Phone() != "" {
		if err := uc.cacheRepo.InvalidateUser(ctx, user.Phone()); err != nil {
			uc.log.Error(fn, "cache invalidate failed", "request_id", req.RequestID, "user_id", req.UserID)
		}
	}

	uc.log.Info(fn, "done", req.RequestID, "user_id", req.UserID)

	resp := &dto.UpdateProfileResponse{
		UserID:   user.ID(),
		UUID:     user.UUID(),
		FullName: user.FullName(),
		Address:  user.Address(),
	}
	if user.Email() != nil {
		resp.Email = user.Email()
	}
	return resp, nil
}
