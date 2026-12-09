
package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/hibiken/asynq"

	"github.com/transpara/backend/app/repository"
	"github.com/transpara/backend/app/service"
	"github.com/transpara/backend/config"
	"github.com/transpara/backend/database"
	"github.com/transpara/backend/helper"
	"github.com/transpara/backend/helper/email"
	"github.com/transpara/backend/helper/notification"
	"github.com/transpara/backend/route"

	_ "github.com/transpara/backend/docs"
)

// @title Transpara API
// @version 1.0
// @description API Documentation for Transpara Backend
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	// 1. Konfigurasi
	cfg := config.Load()

	// 2. Koneksi Database
	db := database.NewPostgresConnection(cfg)
	defer db.Close()

	// 3. JWT Helper
	jwtHelper := helper.NewJWTHelper(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		cfg.JWTExpiredHour,
	)

	// 4. Email Service
	emailService := email.NewEmailService(cfg)

	// 5. Redis Configuration
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}

	// 6. Asynq Client (Producer)
	notificationClient := asynq.NewClient(redisOpt)
	defer func() {
		if err := notificationClient.Close(); err != nil {
			log.Printf("[NOTIFICATION] Gagal menutup Redis client: %v", err)
		}
	}()

	// 7. Asynq Email Worker
	emailWorker, emailMux := notification.NewEmailWorker(
		redisOpt,
		emailService,
	)

	go func() {
		log.Println("[WORKER] Memulai email notification worker...")

		if err := emailWorker.Run(emailMux); err != nil {
			log.Printf("[WORKER] Email worker berhenti: %v", err)
		}
	}()

	defer emailWorker.Shutdown()

	// 8. Dependency Injection

	// Modul Autentikasi
	userRepo := repository.NewUserRepository(db)
	otpRepo := repository.NewOTPRepository(db)
	loginAttemptRepo := repository.NewLoginAttemptRepository(db)
	tokenBlacklistRepo := repository.NewTokenBlacklistRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	passwordResetOTPRepo := repository.NewPasswordResetOTPRepository(db)

	authService := service.NewAuthService(
		userRepo,
		otpRepo,
		loginAttemptRepo,
		tokenBlacklistRepo,
		refreshTokenRepo,
		passwordResetOTPRepo,
		jwtHelper,
		emailService,
	)

	authRoute := route.NewAuthRoute(authService)

	// Modul Notifikasi
	notificationRepo := repository.NewNotificationRepository(db)
	notificationService := service.NewNotificationService(notificationRepo)
	notificationRoute := route.NewNotificationRoute(notificationService)

	// Modul Anggaran dan Voting
	budgetRepo := repository.NewBudgetRepository(db)
	expenseRepo := repository.NewExpenseRequestRepository(db)

	budgetService := service.NewBudgetService(budgetRepo)

	expenseService := service.NewExpenseService(
		budgetRepo,
		expenseRepo,
		userRepo,
		notificationClient,
	)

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
		userRepo,
		notificationClient,
	)

	categoryRoute := route.NewCategoryRoute(categoryService)
	transactionRoute := route.NewTransactionRoute(transactionService)

	// 9. Setup Aplikasi Fiber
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

	// 10. Swagger Documentation
	app.Get("/swagger/*", swagger.HandlerDefault)

	// 11. Setup Routes
	route.SetupRoutes(app, authRoute, jwtHelper, tokenBlacklistRepo)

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

	// Route Notifikasi
	route.SetupNotificationRoutes(
		app,
		notificationRoute,
		jwtHelper,
	)

	// 12. Endpoint Tidak Ditemukan (404)
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Endpoint tidak ditemukan",
		})
	})

	// 13. Jalankan Server
	log.Println("=========================================")
	log.Printf("  %s berjalan di port %s", cfg.AppName, cfg.AppPort)
	log.Printf("  SMTP: %s", cfg.SMTPUsername)
	log.Printf("  Redis: %s", cfg.RedisAddr)
	log.Println("  Background Email Worker: Aktif")
	log.Println("  Swagger: /swagger/index.html")
	log.Println("=========================================")

	log.Println("  POST /api/v1/auth/register")
	log.Println("  POST /api/v1/auth/verify-otp")
	log.Println("  POST /api/v1/auth/resend-otp")
	log.Println("  POST /api/v1/auth/login")
	log.Println("  POST /api/v1/auth/forgot-password")
	log.Println("  POST /api/v1/auth/reset-password")
	log.Println("  POST /api/v1/auth/logout          [JWT required]")
	log.Println("  POST /api/v1/auth/refresh")
	log.Println("  GET  /api/v1/auth/me               [JWT required]")
	log.Println("  GET  /api/v1/auth/profile          [JWT required]")
	log.Println("  PUT  /api/v1/auth/profile          [JWT required]")
	log.Println("  PUT  /api/v1/auth/change-password  [JWT required]")

	log.Println("  GET  /api/v1/budgets                [JWT]")
	log.Println("  GET  /api/v1/budgets/:id            [JWT]")
	log.Println("  POST /api/v1/budgets                [JWT, bendahara]")
	log.Println("  PUT  /api/v1/budgets/:id            [JWT, bendahara]")

	log.Println("  GET  /api/v1/expense-requests       [JWT]")
	log.Println("  GET  /api/v1/expense-requests/:id   [JWT]")
	log.Println("  POST /api/v1/expense-requests       [JWT]")
	log.Println("  POST /api/v1/expense-requests/:id/vote [JWT]")

	log.Println("  GET  /api/v1/categories             [JWT]")
	log.Println("  POST /api/v1/categories             [JWT, bendahara]")

	log.Println("  GET  /api/v1/transactions           [JWT]")
	log.Println("  GET  /api/v1/transactions/summary   [JWT]")
	log.Println("  GET  /api/v1/transactions/:id       [JWT]")
	log.Println("  POST /api/v1/transactions           [JWT, bendahara]")

	log.Println("  GET   /api/v1/notifications                [JWT]")
	log.Println("  GET   /api/v1/notifications/unread-count   [JWT]")
	log.Println("  PATCH /api/v1/notifications/read-all      [JWT]")
	log.Println("  PATCH /api/v1/notifications/:id/read      [JWT]")

	log.Println("=========================================")

	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
