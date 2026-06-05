package usecase

import (
	"context"
	"time"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/domain/entity"
	"auth_service_tryon/internal/domain/valueobject"
	"auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	pkgjwt "auth_service_tryon/pkg/jwt"
	"auth_service_tryon/pkg/logger"
)

// LoginPassword authenticates a user with email/phone + password and returns a RS256 token pair.
type LoginPassword struct {
	userRepo     outbound.UserRepository
	cacheRepo    outbound.CacheRepository
	tokenRepo    outbound.TokenRepository
	sessionRepo  outbound.SessionDeviceRepository
	tokenMgr     *pkgjwt.TokenManager
	sessionLimit int
	log          *logger.Logger
}

func NewLoginPassword(
	userRepo outbound.UserRepository,
	cacheRepo outbound.CacheRepository,
	tokenRepo outbound.TokenRepository,
	sessionRepo outbound.SessionDeviceRepository,
	tokenMgr *pkgjwt.TokenManager,
	sessionLimit int,
	log *logger.Logger,
) *LoginPassword {
	return &LoginPassword{
		userRepo:     userRepo,
		cacheRepo:    cacheRepo,
		tokenRepo:    tokenRepo,
		sessionRepo:  sessionRepo,
		tokenMgr:     tokenMgr,
		sessionLimit: sessionLimit,
		log:          log,
	}
}

func (uc *LoginPassword) Execute(ctx context.Context, req dto.LoginPasswordRequest) (*dto.LoginResponse, error) {
	const fn = "LoginPassword.Execute"

	// --- Validation ---
	if req.Identifier == "" {
		return nil, domain.ErrInvalidCredentials
	}
	if req.Password == "" {
		return nil, domain.ErrPasswordEmpty
	}

	// --- 1. Resolve user: try phone first, fall back to email ---
	user, err := uc.lookupUser(ctx, req.Identifier)
	if err != nil {
		uc.log.Error(fn, "user not found", "identifier", req.Identifier)
		return nil, domain.ErrInvalidCredentials
	}
	_ = uc.cacheRepo.SetUser(ctx, user, 30*24*time.Hour)

	// --- 2. Verify password (constant-time, rule #8: never log password) ---
	if !user.VerifyPassword(req.Password) {
		uc.log.Warn(fn, "invalid_credentials", "user_id", user.ID())
		return nil, domain.ErrInvalidCredentials
	}

	// --- 3. Account must be verified ---
	if !user.PhoneVerified() {
		return nil, domain.ErrAccountNotVerified
	}

	// --- 4. Check account status ---
	if err := user.CanLogin(); err != nil {
		return nil, err
	}

	// --- 5. Generate RS256 token pair (rule #14) ---
	pair, err := uc.tokenMgr.GeneratePair(pkgjwt.GeneratePairInput{
		UserID:   user.ID(),
		UUID:     user.UUID(),
		Phone:    user.Phone(),
		Email:    safeDeref(user.Email()),
		DeviceID: req.Metadata.DeviceID,
	})
	if err != nil {
		uc.log.Error(fn, "generate token pair failed", "user_id", user.ID())
		return nil, err
	}

	// --- 6. Persist tokens in Redis with 1.2× TTL buffer (rule #9) ---
	accessTTL := time.Duration(float64(time.Until(pair.AccessExp)) * 1.2)
	refreshTTL := time.Duration(float64(time.Until(pair.RefreshExp)) * 1.2)

	accessPayload := outbound.TokenPayload{
		UserID: user.ID(), UserUUID: user.UUID(), Phone: user.Phone(),
		PairJTI: pair.RefreshJTI, Type: "access",
		DeviceID: req.Metadata.DeviceID, DeviceName: req.Metadata.DeviceName,
	}
	if err := uc.tokenRepo.Save(ctx, pair.AccessJTI, accessPayload, accessTTL); err != nil {
		uc.log.Error(fn, "save access token failed", "user_id", user.ID())
		return nil, err
	}

	refreshPayload := outbound.TokenPayload{
		UserID: user.ID(), UserUUID: user.UUID(), Phone: user.Phone(),
		PairJTI: pair.AccessJTI, Type: "refresh",
		DeviceID: req.Metadata.DeviceID, DeviceName: req.Metadata.DeviceName,
	}
	if err := uc.tokenRepo.Save(ctx, pair.RefreshJTI, refreshPayload, refreshTTL); err != nil {
		uc.log.Error(fn, "save refresh token failed", "user_id", user.ID())
		return nil, err
	}

	_ = uc.tokenRepo.AddToUserSet(ctx, user.ID(), pair.AccessJTI, accessTTL)
	_ = uc.tokenRepo.AddToUserSet(ctx, user.ID(), pair.RefreshJTI, refreshTTL)

	// --- 7. Session limit enforcement ---
	count, err := uc.sessionRepo.CountActiveByUserID(ctx, user.ID())
	if err == nil && count >= uc.sessionLimit {
		oldestJTI, err := uc.sessionRepo.GetOldestActive(ctx, user.ID())
		if err == nil && oldestJTI != "" {
			_ = uc.sessionRepo.RevokeByJTI(ctx, oldestJTI)
			_ = uc.tokenRepo.Revoke(ctx, oldestJTI)
			uc.log.Info(fn, "session_evicted", "", "user_id", user.ID(), "evicted_jti", logger.MaskToken(oldestJTI))
		}
	}

	// --- 8. Create session device record (non-fatal) ---
	if err := uc.sessionRepo.Create(ctx, outbound.SessionDevice{
		JTI:         pair.RefreshJTI,
		UserID:      user.ID(),
		Exp:         pair.RefreshExp.Unix(),
		UserAgent:   req.UserAgent,
		DeviceToken: req.Metadata.DeviceID,
		DeviceName:  req.Metadata.DeviceName,
	}); err != nil {
		uc.log.Error(fn, "create session device failed", "user_id", user.ID())
	}

	uc.log.Info(fn, "login_success", "", "user_id", user.ID(), "access_jti", logger.MaskToken(pair.AccessJTI))

	return &dto.LoginResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		UserID:       user.ID(),
		UUID:         user.UUID(),
	}, nil
}

// lookupUser tries GetByPhone first, then falls back to GetByEmail.
func (uc *LoginPassword) lookupUser(ctx context.Context, identifier string) (*entity.UserAccount, error) {
	normalized, err := valueobject.NormalizePhone(identifier)
	if err == nil {
		user, err := uc.userRepo.GetByPhone(ctx, normalized)
		if err == nil {
			return user, nil
		}
	}
	return uc.userRepo.GetByEmail(ctx, identifier)
}

// safeDeref returns the string value of a pointer, or "" if nil.
func safeDeref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
