package usecase

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"auth_service_tryon/internal/domain"
	"auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase/dto"
	"auth_service_tryon/pkg/crypto"
	pkgjwt "auth_service_tryon/pkg/jwt"
	"auth_service_tryon/pkg/logger"
)

// Register creates a new account with email+password and returns a JWT pair immediately.
// No OTP verification required.
type Register struct {
	userRepo     outbound.UserRepository
	cacheRepo    outbound.CacheRepository
	tokenRepo    outbound.TokenRepository
	sessionRepo  outbound.SessionDeviceRepository
	tokenMgr     *pkgjwt.TokenManager
	sessionLimit int
	log          *logger.Logger
}

func NewRegister(
	userRepo outbound.UserRepository,
	cacheRepo outbound.CacheRepository,
	tokenRepo outbound.TokenRepository,
	sessionRepo outbound.SessionDeviceRepository,
	tokenMgr *pkgjwt.TokenManager,
	sessionLimit int,
	log *logger.Logger,
) *Register {
	return &Register{
		userRepo:     userRepo,
		cacheRepo:    cacheRepo,
		tokenRepo:    tokenRepo,
		sessionRepo:  sessionRepo,
		tokenMgr:     tokenMgr,
		sessionLimit: sessionLimit,
		log:          log,
	}
}

func (uc *Register) Execute(ctx context.Context, req dto.RegisterRequest) (*dto.LoginResponse, error) {
	const fn = "Register.Execute"

	// --- Validation ---
	email := strings.TrimSpace(req.Email)
	if email == "" {
		return nil, fmt.Errorf("%s: email is required", fn)
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, fmt.Errorf("%s: invalid email format", fn)
	}
	if req.Password == "" {
		return nil, domain.ErrPasswordEmpty
	}
	if req.Metadata.DeviceID == "" {
		return nil, domain.ErrDeviceIDRequired
	}

	// --- 1. Check email not already taken ---
	_, err := uc.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return nil, domain.ErrEmailAlreadyTaken
	}
	if !errors.Is(err, domain.ErrUserNotFound) {
		return nil, err
	}

	// --- 2. Hash password ---
	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("%s: hash password failed: %w", fn, err)
	}

	// --- 3. Create user (status=active, phone_verified=true, no phone) ---
	user, err := uc.userRepo.CreateEmailUser(ctx, email, req.FullName, hash)
	if err != nil {
		uc.log.Error(fn, fmt.Sprintf("create user failed: %v", err), "request_id", req.RequestID)
		return nil, err
	}

	// --- 4. Cache user ---
	_ = uc.cacheRepo.SetUser(ctx, user, 30*24*time.Hour)

	// --- 5. Generate RS256 token pair ---
	pair, err := uc.tokenMgr.GeneratePair(pkgjwt.GeneratePairInput{
		UserID:   user.ID(),
		UUID:     user.UUID(),
		Phone:    user.Phone(),
		Email:    email,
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
		return nil, err
	}
	refreshPayload := outbound.TokenPayload{
		UserID: user.ID(), UserUUID: user.UUID(), Phone: user.Phone(),
		PairJTI: pair.AccessJTI, Type: "refresh",
		DeviceID: req.Metadata.DeviceID, DeviceName: req.Metadata.DeviceName,
	}
	if err := uc.tokenRepo.Save(ctx, pair.RefreshJTI, refreshPayload, refreshTTL); err != nil {
		return nil, err
	}
	_ = uc.tokenRepo.AddToUserSet(ctx, user.ID(), pair.AccessJTI, accessTTL)
	_ = uc.tokenRepo.AddToUserSet(ctx, user.ID(), pair.RefreshJTI, refreshTTL)

	uc.log.Info(fn, "register_success", req.RequestID, "user_id", user.ID())

	return &dto.LoginResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		UserID:       user.ID(),
		UUID:         user.UUID(),
	}, nil
}
