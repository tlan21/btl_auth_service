package usecase

import (
	"context"
	"time"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	pkgjwt "auth_service_tryon/pkg/jwt"
	"auth_service_tryon/pkg/logger"
)

// RefreshToken rotates a refresh token pair (rule #15).
// On replay of a used refresh token, all sessions of the user are revoked.
type RefreshToken struct {
	tokenRepo   outbound.TokenRepository
	sessionRepo outbound.SessionDeviceRepository
	tokenMgr    *pkgjwt.TokenManager
	log         *logger.Logger
}

func NewRefreshToken(
	tokenRepo outbound.TokenRepository,
	sessionRepo outbound.SessionDeviceRepository,
	tokenMgr *pkgjwt.TokenManager,
	log *logger.Logger,
) *RefreshToken {
	return &RefreshToken{tokenRepo: tokenRepo, sessionRepo: sessionRepo, tokenMgr: tokenMgr, log: log}
}

func (uc *RefreshToken) Execute(ctx context.Context, req dto.RefreshTokenRequest) (*dto.LoginResponse, error) {
	const fn = "RefreshToken.Execute"

	if req.RefreshToken == "" {
		return nil, domain.ErrSignKeyInvalid
	}

	// 1. Parse and verify RS256 signature
	claims, err := uc.tokenMgr.ParseRefreshToken(req.RefreshToken)
	if err != nil {
		uc.log.Warn(fn, "invalid_refresh_token", "err", err.Error())
		return nil, domain.ErrSignKeyInvalid
	}

	oldJTI := claims.RegisteredClaims.ID

	// 2. Replay detection (rule #15) — check before marking used
	used, err := uc.tokenRepo.IsUsed(ctx, oldJTI)
	if err != nil {
		return nil, err
	}
	if used {
		// Replay attack: revoke all sessions immediately
		uc.log.Warn(fn, "replay_attack_detected", "user_id", claims.UserID, "jti", logger.MaskToken(oldJTI))
		_ = uc.tokenRepo.RevokeAllByUserID(ctx, claims.UserID)
		_ = uc.sessionRepo.RevokeAllByUserID(ctx, claims.UserID)
		return nil, domain.ErrSignKeyInvalid
	}

	// 3. Verify token exists and is not revoked in Redis
	oldPayload, err := uc.tokenRepo.Get(ctx, oldJTI)
	if err != nil || oldPayload == nil {
		return nil, domain.ErrSignKeyInvalid
	}
	if oldPayload.Revoked {
		return nil, domain.ErrSignKeyInvalid
	}

	// 4. Mark old refresh token as used (atomic)
	if err := uc.tokenRepo.MarkUsed(ctx, oldJTI); err != nil {
		return nil, err
	}

	// 5. Revoke old session device
	_ = uc.sessionRepo.RevokeByJTI(ctx, oldJTI)

	// 6. Issue new token pair
	pair, err := uc.tokenMgr.GeneratePair(pkgjwt.GeneratePairInput{
		UserID:   claims.UserID,
		UUID:     claims.UUID,
		Phone:    oldPayload.Phone,
		DeviceID: oldPayload.DeviceID,
	})
	if err != nil {
		uc.log.Error(fn, "generate token pair failed", "user_id", claims.UserID)
		return nil, err
	}

	// 7. Persist new tokens with 1.2× TTL
	accessTTL := time.Duration(float64(time.Until(pair.AccessExp)) * 1.2)
	refreshTTL := time.Duration(float64(time.Until(pair.RefreshExp)) * 1.2)

	if err := uc.tokenRepo.Save(ctx, pair.AccessJTI, outbound.TokenPayload{
		UserID: claims.UserID, UserUUID: claims.UUID, Phone: oldPayload.Phone,
		PairJTI: pair.RefreshJTI, Type: "access",
		DeviceID: oldPayload.DeviceID, DeviceName: oldPayload.DeviceName,
	}, accessTTL); err != nil {
		return nil, err
	}
	if err := uc.tokenRepo.Save(ctx, pair.RefreshJTI, outbound.TokenPayload{
		UserID: claims.UserID, UserUUID: claims.UUID, Phone: oldPayload.Phone,
		PairJTI: pair.AccessJTI, Type: "refresh",
		DeviceID: oldPayload.DeviceID, DeviceName: oldPayload.DeviceName,
	}, refreshTTL); err != nil {
		return nil, err
	}

	_ = uc.tokenRepo.AddToUserSet(ctx, claims.UserID, pair.AccessJTI, accessTTL)
	_ = uc.tokenRepo.AddToUserSet(ctx, claims.UserID, pair.RefreshJTI, refreshTTL)

	// 8. Create new session device record (carry device metadata from old payload)
	_ = uc.sessionRepo.Create(ctx, outbound.SessionDevice{
		JTI:         pair.RefreshJTI,
		UserID:      claims.UserID,
		Exp:         pair.RefreshExp.Unix(),
		DeviceToken: oldPayload.DeviceID,
		DeviceName:  oldPayload.DeviceName,
	})

	uc.log.Info(fn, "token_rotated", "", "user_id", claims.UserID, "new_jti", logger.MaskToken(pair.RefreshJTI))

	return &dto.LoginResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		UserID:       claims.UserID,
		UUID:         claims.UUID,
	}, nil
}
