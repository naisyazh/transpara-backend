
package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	_ "github.com/transpara/backend/docs"
	"github.com/transpara/backend/app/repository"
	"github.com/transpara/backend/app/service"
	"github.com/transpara/backend/config"
	"github.com/transpara/backend/database"
	"github.com/transpara/backend/helper"
	"github.com/transpara/backend/helper/email"
	"github.com/transpara/backend/route"
)

// @title Transpara Backend API
// @version 1.0
// @description API Documentation for Transpara Backend.
// @description Backend untuk sistem pengelolaan anggaran, voting, dan transaksi keuangan.
// @host localhost:8080
// @BasePath /api/v1
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Masukkan token dengan format: Bearer <token>

func main() {
	// ── 1. Konfigurasi ────────────────────────────────────────────
	cfg := config.Load()

	// ── 2. Koneksi Database ───────────────────────────────────────
	db := database.NewMySQLConnection(cfg)
	defer db.Close()

	// ── 3. JWT Helper ─────────────────────────────────────────────
	jwtHelper := helper.NewJWTHelper(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTExpiredHour)

	// ── 4. Email Service ──────────────────────────────────────────
	emailService := email.NewEmailService(cfg)

	// ── 5. Dependency Injection ───────────────────────────────────

	// Modul Autentikasi
	userRepo := repository.NewUserRepository(db)
	otpRepo := repository.NewOTPRepository(db)
	loginAttemptRepo := repository.NewLoginAttemptRepository(db)
	tokenBlacklistRepo := repository.NewTokenBlacklistRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	passwordResetRepo := repository.NewPasswordResetRepository(db)

	authService := service.NewAuthService(
		userRepo,
		otpRepo,
		loginAttemptRepo,
		tokenBlacklistRepo,
		refreshTokenRepo,
		passwordResetRepo,
		jwtHelper,
		emailService,
	)

	authRoute := route.NewAuthRoute(authService)

	// Modul Anggaran dan Voting
	budgetRepo := repository.NewBudgetRepository(db)
	expenseRepo := repository.NewExpenseRequestRepository(db)

	budgetService := service.NewBudgetService(budgetRepo)
	expenseService := service.NewExpenseService(budgetRepo, expenseRepo)

	budgetRoute := route.NewBudgetRoute(budgetService)
	expenseRoute := route.NewExpenseRoute(expenseService)

	// Modul Transaksi Keuangan
	categoryRepo := repository.NewCategoryRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	categoryService := service.NewCategoryService(categoryRepo)
	transactionService := service.NewTransactionService(
		transactionRepo,
		categoryRepo,
		expenseService,
	)

	categoryRoute := route.NewCategoryRoute(categoryService)
	transactionRoute := route.NewTransactionRoute(transactionService)

	// ── 6. Setup Aplikasi Fiber ───────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName: cfg.AppName,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			message := "Terjadi kesalahan pada server"

			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				message = e.Message
			}

			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"message": message,
			})
		},
	})

	// ── 7. Routes ─────────────────────────────────────────────────
	route.SetupRoutes(app, authRoute, jwtHelper)

	route.SetupBudgetRoutes(
		app,
		budgetRoute,
		expenseRoute,
		jwtHelper,
		db,
	)

	route.SetupTransactionRoutes(
		app,
		transactionRoute,
		categoryRoute,
		jwtHelper,
		db,
	)

	// ── 8. Endpoint Tidak Ditemukan (404) ─────────────────────────
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Endpoint tidak ditemukan",
		})
	})

	// ── 9. Jalankan Server ────────────────────────────────────────
	log.Printf("=========================================")
	log.Printf("  %s berjalan di port %s", cfg.AppName, cfg.AppPort)
	log.Printf("  SMTP: %s", cfg.SMTPUsername)
	log.Printf("=========================================")
	log.Printf("  Swagger: /swagger/index.html")
	log.Printf("  POST /api/v1/auth/register")
	log.Printf("  POST /api/v1/auth/verify-otp")
	log.Printf("  POST /api/v1/auth/resend-otp")
	log.Printf("  POST /api/v1/auth/login")
	log.Printf("  POST /api/v1/auth/logout      [JWT required]")
	log.Printf("  GET  /api/v1/auth/me          [JWT required]")
	log.Printf("  GET  /api/v1/auth/profile     [JWT required]")
	log.Printf("  PUT  /api/v1/auth/profile     [JWT required]")
	log.Printf("  PUT  /api/v1/auth/change-password [JWT required]")
	log.Printf("  GET  /api/v1/budgets          [JWT]")
	log.Printf("  GET  /api/v1/budgets/:id      [JWT]")
	log.Printf("  POST /api/v1/budgets          [JWT, bendahara]")
	log.Printf("  PUT  /api/v1/budgets/:id      [JWT, bendahara]")
	log.Printf("  GET  /api/v1/expense-requests     [JWT]")
	log.Printf("  GET  /api/v1/expense-requests/:id [JWT]")
	log.Printf("  POST /api/v1/expense-requests     [JWT]")
	log.Printf("  POST /api/v1/expense-requests/:id/vote [JWT]")
	log.Printf("  GET  /api/v1/categories       [JWT]")
	log.Printf("  POST /api/v1/categories      [JWT, bendahara]")
	log.Printf("  GET  /api/v1/transactions    [JWT]")
	log.Printf("  GET  /api/v1/transactions/summary [JWT]")
	log.Printf("  GET  /api/v1/transactions/:id [JWT]")
	log.Printf("  POST /api/v1/transactions    [JWT, bendahara]")
	log.Printf("=========================================")

	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
