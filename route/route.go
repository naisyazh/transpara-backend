package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/transpara/backend/helper"
	"github.com/transpara/backend/middleware"
)

// SetupRoutes mendaftarkan route modul Autentikasi ke aplikasi Fiber.
// Pola URL: /api/v1/<modul>/<aksi>
//
// Route modul lain didaftarkan lewat fungsi terpisah dari main.go:
//   - SetupBudgetRoutes      (budget_setup.go)
//   - SetupTransactionRoutes (transaction_setup.go)
func SetupRoutes(app *fiber.App, authHandler *AuthRoute, jwtHelper *helper.JWTHelper) {
	api := app.Group("/api/v1")

	// ── Health Check ──────────────────────────────────────────────
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "Server Transpara berjalan dengan baik",
		})
	})

	// ── Modul Autentikasi — Public (tidak butuh token) ────────────
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/verify-otp", authHandler.VerifyOTP)
	auth.Post("/resend-otp", authHandler.ResendOTP)
	auth.Post("/login", authHandler.Login)

	// ── Contoh endpoint yang dilindungi JWT ───────────────────────
	// Endpoint ini membutuhkan header: Authorization: Bearer <token>
	// Middleware RequireAuth akan memvalidasi token sebelum masuk ke handler.
	//
	// Endpoint /me mengembalikan data user dari token (tanpa query DB).
	auth.Get("/me", middleware.RequireAuth(jwtHelper), func(c *fiber.Ctx) error {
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

	// ── Endpoint Profil (dilindungi JWT) ──────────────────────────
	// GET  /api/v1/auth/profile       — ambil profil lengkap dari DB
	// PUT  /api/v1/auth/profile       — perbarui nama dan telepon
	// PUT  /api/v1/auth/change-password — ganti password
	auth.Get("/profile", middleware.RequireAuth(jwtHelper), authHandler.GetProfile)
	auth.Put("/profile", middleware.RequireAuth(jwtHelper), authHandler.UpdateProfile)
	auth.Put("/change-password", middleware.RequireAuth(jwtHelper), authHandler.ChangePassword)

	// ── Logout (dilindungi JWT) ───────────────────────────────────
	// POST /api/v1/auth/logout — invalidasi token JWT aktif
	auth.Post("/logout", middleware.RequireAuth(jwtHelper), authHandler.Logout)
}