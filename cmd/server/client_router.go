package main

import (
	"github.com/gofiber/fiber/v2"

	"auth_service_tryon/internal/adapter/inbound/http/handler"
)

type clientRoutes struct {
	registerH   *handler.RegisterHandler
	passwordH   *handler.PasswordHandler
	loginH      *handler.LoginHandler
	profileH    *handler.ProfileHandler
	verifyToken fiber.Handler
}

func registerClientRoutes(app *fiber.App, routes clientRoutes) {
	api := app.Group("/api/v1")

	// Registration — email+password, returns tokens immediately
	api.Post("/register", routes.registerH.Register)

	// Authentication
	api.Post("/login", routes.loginH.Login)
	api.Post("/login/oauth", routes.loginH.LoginOAuth) // Google OAuth2
	api.Post("/token/refresh", routes.loginH.RefreshToken)
	api.Post("/logout", routes.verifyToken, routes.loginH.Logout)

	// Password reset (2-step: forgot → reset)
	api.Post("/forgot-password", routes.passwordH.ForgotPassword)
	api.Put("/reset-password/:user_id", routes.passwordH.ResetPassword)

	// Profile (authenticated)
	api.Get("/profile", routes.verifyToken, routes.profileH.GetMyProfile)
	api.Put("/profile", routes.verifyToken, routes.profileH.UpdateMyProfile)
}
