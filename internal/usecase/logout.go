package usecase

import (
	"context"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	pkgjwt "auth_service_tryon/pkg/jwt"
	"auth_service_tryon/pkg/logger"
)

// Logout revokes the current session's tokens and session device record.
type Logout struct {
	tokenRepo   outbound.TokenRepository
	sessionRepo outbound.SessionDeviceRepository
	tokenMgr    *pkgjwt.TokenManager
	log         *logger.Logger
}

func NewLogout(
	tokenRepo outbound.TokenRepository,
	sessionRepo outbound.SessionDeviceRepository,
	tokenMgr *pkgjwt.TokenManager,
	log *logger.Logger,
) *Logout {
	return &Logout{tokenRepo: tokenRepo, sessionRepo: sessionRepo, tokenMgr: tokenMgr, log: log}
}

func (uc *Logout) Execute(ctx context.Context, req dto.LogoutRequest) (string, error) {
	const fn = "Logout.Execute"

	if req.RefreshToken == "" {
		return "", domain.ErrSignKeyInvalid
	}

	claims, err := uc.tokenMgr.ParseRefreshToken(req.RefreshToken)
	if err != nil {
		return "", domain.ErrSignKeyInvalid
	}
	refreshJTI := claims.RegisteredClaims.ID
	refreshPayload, err := uc.tokenRepo.Get(ctx, refreshJTI)
	if err != nil {
		return "", err
	}
	accessPairJTI := ""
	if refreshPayload != nil {
		accessPairJTI = refreshPayload.PairJTI
	}

	if req.AccessJTI != "" {
		if err := uc.tokenRepo.Revoke(ctx, req.AccessJTI); err != nil {
			return "", err
		}
	}
	if accessPairJTI != "" && accessPairJTI != req.AccessJTI {
		if err := uc.tokenRepo.Revoke(ctx, accessPairJTI); err != nil {
			return "", err
		}
	}

	if err := uc.tokenRepo.Revoke(ctx, refreshJTI); err != nil {
		return "", err
	}
	if err := uc.sessionRepo.RevokeByJTI(ctx, refreshJTI); err != nil && err != domain.ErrSessionNotFound {
		return "", err
	}

	uc.log.Info(fn, "logout_success", "", "user_id", req.UserID, "refresh_jti", logger.MaskToken(refreshJTI))
	if req.Subject != "" {
		return req.Subject, nil
	}
	return claims.Phone, nil
}
