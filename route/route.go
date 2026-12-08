
package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/helper"
	"github.com/transpara/backend/middleware"
)

// SetupRoutes mendaftarkan route modul Autentikasi ke aplikasi Fiber.
// Pola URL: /api/v1/<modul>/<aksi>
//
// Route modul lain didaftarkan lewat fungsi terpisah dari main.go:
//   - SetupBudgetRoutes
//   - SetupTransactionRoutes
func SetupRoutes(app *fiber.App, authHandler *AuthRoute, jwtHelper *helper.JWTHelper, blacklistRepo model.TokenBlacklistRepository) {

	// ── Swagger Documentation ────────────────────────────────────
	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")

	// ── Health Check ─────────────────────────────────────────────
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "Server Transpara berjalan dengan baik",
		})
	})

	// ── Modul Autentikasi — Public ────────────────────────────────
	auth := api.Group("/auth")

	auth.Post("/register", authHandler.Register)
	auth.Post("/verify-otp", authHandler.VerifyOTP)
	auth.Post("/resend-otp", authHandler.ResendOTP)
	auth.Post("/login", authHandler.Login)

	// ── Endpoint yang dilindungi JWT ─────────────────────────────
	auth.Get("/me", middleware.RequireAuth(jwtHelper, blacklistRepo), func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "Data user berhasil diambil",
			"data": fiber.Map{
				"user_id": c.Locals("userID"),
				"name":    c.Locals("userName"),
				"email":   c.Locals("userEmail"),
			},
		})
	})

	// ── Endpoint Profil ──────────────────────────────────────────
	auth.Get("/profile", middleware.RequireAuth(jwtHelper, blacklistRepo), authHandler.GetProfile)
	auth.Put("/profile", middleware.RequireAuth(jwtHelper, blacklistRepo), authHandler.UpdateProfile)
	auth.Put("/change-password", middleware.RequireAuth(jwtHelper, blacklistRepo), authHandler.ChangePassword)

	// ── Logout ───────────────────────────────────────────────────
	auth.Post("/logout", middleware.RequireAuth(jwtHelper, blacklistRepo), authHandler.Logout)

	// ── Refresh Token ─────────────────────────────────────────────
	auth.Post("/refresh", authHandler.RefreshToken)

	// ── Reset Password (publik) ────────────────────────────────────
	auth.Post("/forgot-password", authHandler.ForgotPassword)
	auth.Post("/reset-password", authHandler.ResetPassword)
}
