// cmd/server/main.go — DI wiring only, no business logic.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	"auth_service_tryon/internal/adapter/inbound/http/handler"
	httpmiddleware "auth_service_tryon/internal/adapter/inbound/http/middleware"
	oauthadapter "auth_service_tryon/internal/adapter/outbound/oauth"
	pgadapter "auth_service_tryon/internal/adapter/outbound/postgres"
	redisadapter "auth_service_tryon/internal/adapter/outbound/redis"
	"auth_service_tryon/internal/port/outbound"
	"auth_service_tryon/internal/usecase"
	"auth_service_tryon/pkg/config"
	pkgjwt "auth_service_tryon/pkg/jwt"
	"auth_service_tryon/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.New()

	// --- Infrastructure ---
	conn := mustNewPGConn(cfg.PostgresURL)
	defer conn.Close(context.Background())

	rdb := mustNewRedis(cfg.RedisURL)
	defer rdb.Close()

	rdbToken := mustNewRedis(cfg.RedisTokenURL)
	defer rdbToken.Close()

	// --- JWT Token Manager ---
	tokenMgr, err := pkgjwt.NewWithConfig(
		cfg.PrivateKeyPath, cfg.PublicKeyPath,
		cfg.AccessTokenTTL, cfg.RefreshTokenTTL,
	)
	if err != nil {
		panic(fmt.Sprintf("jwt token manager: %v", err))
	}

	// --- Outbound Adapters ---
	userRepo := pgadapter.NewUserPGRepo(conn)
	socialAccountRepo := pgadapter.NewSocialAccountPGRepo(conn)
	sessionDeviceRepo := pgadapter.NewSessionDevicePGRepo(conn)

	googleValidator := oauthadapter.NewGoogleOAuthValidator(cfg.GoogleClientIDs, log)
	oauthProviders := map[string]outbound.OAuthProvider{
		"google": googleValidator,
	}

	cacheRepo := redisadapter.NewUserCacheRepo(rdb)
	signKeyRepo := redisadapter.NewSignKeyRepo(rdb)
	rateLimiter := redisadapter.NewRateLimiterRepo(rdb)
	tokenRepo := redisadapter.NewTokenRepo(rdbToken)

	// --- Use Cases ---
	registerUC := usecase.NewRegister(
		userRepo, cacheRepo, tokenRepo, sessionDeviceRepo,
		tokenMgr, cfg.UserActiveSessionLimit, log,
	)
	loginUC := usecase.NewLoginPassword(
		userRepo, cacheRepo, tokenRepo, sessionDeviceRepo,
		tokenMgr, cfg.UserActiveSessionLimit, log,
	)
	loginOAuthUC := usecase.NewLoginOAuth(
		oauthProviders, socialAccountRepo, userRepo, cacheRepo, tokenRepo, sessionDeviceRepo,
		tokenMgr, cfg.UserActiveSessionLimit, log,
	)
	forgotPasswordUC := usecase.NewForgotPassword(userRepo, signKeyRepo, log)
	resetPasswordUC := usecase.NewResetPassword(
		userRepo, cacheRepo, signKeyRepo, tokenRepo, sessionDeviceRepo, rateLimiter, log, cfg.ResetPasswordRateLimit,
	)
	refreshTokenUC := usecase.NewRefreshToken(tokenRepo, sessionDeviceRepo, tokenMgr, log)
	logoutUC := usecase.NewLogout(tokenRepo, sessionDeviceRepo, tokenMgr, log)
	getUserProfileUC := usecase.NewGetUserProfile(userRepo, cacheRepo, log)
	updateProfileUC := usecase.NewUpdateProfile(userRepo, cacheRepo, log)

	// --- HTTP Handlers ---
	registerH := handler.NewRegisterHandler(registerUC)
	passwordH := handler.NewPasswordHandler(forgotPasswordUC, resetPasswordUC)
	loginH := handler.NewLoginHandler(loginUC, loginOAuthUC, refreshTokenUC, logoutUC)
	profileH := handler.NewProfileHandler(getUserProfileUC, updateProfileUC)

	// --- Fiber App ---
	app := fiber.New(fiber.Config{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	})
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSAllowedOrigins,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     cfg.CORSAllowedHeaders,
		AllowCredentials: cfg.CORSAllowedOrigins != "*",
		MaxAge:           cfg.CORSMaxAge,
	}))
	app.Use(httpmiddleware.RequestID)

	registerClientRoutes(app, clientRoutes{
		registerH:   registerH,
		passwordH:   passwordH,
		loginH:      loginH,
		profileH:    profileH,
		verifyToken: httpmiddleware.VerifyToken(tokenMgr, tokenRepo),
	})

	addr := ":" + cfg.Port
	log.Info("main", "server_starting", "", "addr", addr)
	if err := app.Listen(addr); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

func mustNewPGConn(dsn string) *pgx.Conn {
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		panic(fmt.Sprintf("pgx connect: %v", err))
	}
	return conn
}

func mustNewRedis(url string) *redis.Client {
	opt, err := redis.ParseURL(url)
	if err != nil {
		opt = &redis.Options{Addr: url}
	}
	return redis.NewClient(opt)
}
