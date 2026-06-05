package usecase

import (
	"context"
	"errors"
	"time"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/domain/entity"
	"auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	pkgjwt "auth_service_tryon/pkg/jwt"
	"auth_service_tryon/pkg/logger"
)

// LoginOAuth authenticates a user via Google or Facebook OAuth and returns a RS256 token pair.
type LoginOAuth struct {
	providers    map[string]outbound.OAuthProvider
	socialRepo   outbound.SocialAccountRepository
	userRepo     outbound.UserRepository
	cacheRepo    outbound.CacheRepository
	tokenRepo    outbound.TokenRepository
	sessionRepo  outbound.SessionDeviceRepository
	tokenMgr     *pkgjwt.TokenManager
	sessionLimit int
	log          *logger.Logger
}

// NewLoginOAuth creates a new LoginOAuth use case.
func NewLoginOAuth(
	providers map[string]outbound.OAuthProvider,
	socialRepo outbound.SocialAccountRepository,
	userRepo outbound.UserRepository,
	cacheRepo outbound.CacheRepository,
	tokenRepo outbound.TokenRepository,
	sessionRepo outbound.SessionDeviceRepository,
	tokenMgr *pkgjwt.TokenManager,
	sessionLimit int,
	log *logger.Logger,
) *LoginOAuth {
	return &LoginOAuth{
		providers:    providers,
		socialRepo:   socialRepo,
		userRepo:     userRepo,
		cacheRepo:    cacheRepo,
		tokenRepo:    tokenRepo,
		sessionRepo:  sessionRepo,
		tokenMgr:     tokenMgr,
		sessionLimit: sessionLimit,
		log:          log,
	}
}

func (uc *LoginOAuth) Execute(ctx context.Context, req dto.LoginOAuthRequest) (*dto.LoginResponse, error) {
	const fn = "LoginOAuth.Execute"

	// --- Validation ---
	if req.Metadata.DeviceID == "" {
		return nil, domain.ErrDeviceIDRequired
	}

	// --- 1. Resolve provider ---
	provider, ok := uc.providers[req.ProviderName]
	if !ok {
		return nil, domain.ErrOAuthProviderUnsupported
	}

	// --- 2. Validate token with provider API ---
	tokenType := req.ProviderTokenType
	if tokenType == "" {
		tokenType = "access_token"
	}
	oauthInfo, err := provider.ValidateToken(ctx, req.ProviderAccessToken, tokenType)
	if err != nil {
		uc.log.Warn(fn, "token_validation_failed", "provider", req.ProviderName)
		return nil, err
	}

	// --- 3. Resolve user (find or create) ---
	user, err := uc.resolveUser(ctx, fn, req.ProviderName, oauthInfo)
	if err != nil {
		return nil, err
	}

	// --- 4. Check account status ---
	if err := user.CanLogin(); err != nil {
		return nil, err
	}

	// --- 5. Generate RS256 token pair ---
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

	accessTTL := time.Duration(float64(time.Until(pair.AccessExp)) * 1.2)
	refreshTTL := time.Duration(float64(time.Until(pair.RefreshExp)) * 1.2)

	// --- 6. Persist tokens in Redis ---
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
		}
	}

	// --- 8. Create session device ---
	if err := uc.sessionRepo.Create(ctx, outbound.SessionDevice{
		JTI: pair.RefreshJTI, UserID: user.ID(), Exp: pair.RefreshExp.Unix(),
		UserAgent: req.UserAgent, DeviceToken: req.Metadata.DeviceID,
		DeviceName: req.Metadata.DeviceName,
	}); err != nil {
		uc.log.Error(fn, "create session device failed", "user_id", user.ID())
	}

	uc.log.Info(fn, "oauth_login_success", "", "provider", req.ProviderName, "user_id", user.ID())

	return &dto.LoginResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		UserID:       user.ID(),
		UUID:         user.UUID(),
	}, nil
}

// resolveUser finds or creates the UserAccount for this OAuth login.
func (uc *LoginOAuth) resolveUser(ctx context.Context, fn, providerName string, info *outbound.OAuthUserInfo) (*entity.UserAccount, error) {
	// Case 1: social account already linked
	existing, err := uc.socialRepo.GetByProvider(ctx, providerName, info.ProviderUserID)
	if err == nil {
		user, err := uc.userRepo.GetByID(ctx, existing.UserID())
		if err != nil {
			uc.log.Error(fn, "user not found for social account", "user_id", existing.UserID())
			return nil, domain.ErrUserNotFound
		}
		existing.UpdateToken(info.AccessToken)
		existing.UpdateDisplayNameIfEmpty(info.DisplayName)
		_, _ = uc.socialRepo.Upsert(ctx, existing)
		if uc.cacheRepo != nil {
			_ = uc.cacheRepo.SetUser(ctx, user, 30*24*time.Hour)
		}
		return user, nil
	}
	if !errors.Is(err, domain.ErrUserNotFound) {
		return nil, err
	}

	// Case 2: not linked — find or create user
	if uc.userRepo == nil {
		return nil, domain.ErrUserNotFound
	}
	var user *entity.UserAccount
	if info.Email != "" {
		user, err = uc.userRepo.GetByEmail(ctx, info.Email)
		if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
			return nil, err
		}
	}
	if user == nil {
		user, err = uc.userRepo.CreateOAuthUser(ctx, info.Email, info.DisplayName)
		if err != nil {
			uc.log.Error(fn, "create oauth user failed", "provider", providerName)
			return nil, err
		}
		uc.log.Info(fn, "new_oauth_user_created", "", "user_id", user.ID(), "provider", providerName)
	}

	newSocial := entity.NewSocialAccount(user.ID(), providerName, info.ProviderUserID,
		info.Email, info.DisplayName, info.AccessToken)
	if _, err := uc.socialRepo.Upsert(ctx, newSocial); err != nil {
		uc.log.Error(fn, "upsert social account failed", "user_id", user.ID())
		return nil, err
	}
	if uc.cacheRepo != nil {
		_ = uc.cacheRepo.SetUser(ctx, user, 30*24*time.Hour)
	}
	return user, nil
}
