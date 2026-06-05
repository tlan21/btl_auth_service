package usecase

import (
	"context"
	"time"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/domain/entity"
	outbound "auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	"auth_service_tryon/pkg/logger"
)

type GetUserProfile struct {
	userRepo  outbound.UserRepository
	cacheRepo outbound.CacheRepository
	log       *logger.Logger
}

func NewGetUserProfile(userRepo outbound.UserRepository, cacheRepo outbound.CacheRepository, log *logger.Logger) *GetUserProfile {
	return &GetUserProfile{userRepo: userRepo, cacheRepo: cacheRepo, log: log}
}

func (uc *GetUserProfile) Execute(ctx context.Context, req dto.GetUserProfileRequest) (*dto.GetUserProfileResponse, error) {
	const fn = "GetUserProfile.Execute"
	if req.UserID <= 0 {
		return nil, domain.ErrInvalidUserID
	}

	uc.log.Info(fn, "start", req.RequestID, "user_id", req.UserID)

	if req.Phone != "" {
		cached, err := uc.cacheRepo.GetUser(ctx, req.Phone)
		if err != nil {
			uc.log.Error(fn, "cache lookup failed", "request_id", req.RequestID, "user_id", req.UserID)
		} else if cached != nil && cached.ID() == req.UserID && !cached.CreatedAt().IsZero() {
			uc.log.Info(fn, "cache_hit", req.RequestID, "user_id", req.UserID)
			return toGetUserProfileResponse(cached), nil
		}
	}

	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		uc.log.Error(fn, "get user by id failed", "request_id", req.RequestID, "user_id", req.UserID)
		return nil, err
	}

	if err := uc.cacheRepo.SetUser(ctx, user, 30*24*time.Hour); err != nil {
		uc.log.Error(fn, "cache set failed", "request_id", req.RequestID, "user_id", req.UserID)
	}

	uc.log.Info(fn, "done", req.RequestID, "user_id", req.UserID)
	return toGetUserProfileResponse(user), nil
}

func toGetUserProfileResponse(user *entity.UserAccount) *dto.GetUserProfileResponse {
	return &dto.GetUserProfileResponse{
		UserID:        user.ID(),
		UUID:          user.UUID(),
		Phone:         user.Phone(),
		Email:         user.Email(),
		FullName:      user.FullName(),
		Address:       user.Address(),
		PhoneVerified: user.PhoneVerified(),
		Status:        string(user.Status()),
		CreatedAt:     user.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:     user.UpdatedAt().UTC().Format(time.RFC3339),
	}
}
