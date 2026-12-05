package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/app/service"
)

// AuthRoute menerima semua request HTTP untuk modul autentikasi.
// Tidak ada business logic di sini — semua diteruskan ke use case.
type AuthRoute struct {
	authService service.AuthService
}

func NewAuthRoute(authService service.AuthService) *AuthRoute {
	return &AuthRoute{authService: authService}
}

// Register — POST /api/v1/auth/register
func (d *AuthRoute) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	result, err := d.authService.Register(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": result.Message,
		"data":    result.User,
	})
}

// VerifyOTP — POST /api/v1/auth/verify-otp
func (d *AuthRoute) VerifyOTP(c *fiber.Ctx) error {
	var req model.VerifyOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	userResponse, err := d.authService.VerifyOTP(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Verifikasi berhasil, akun Anda sudah aktif",
		"data":    userResponse,
	})
}

// ResendOTP — POST /api/v1/auth/resend-otp
func (d *AuthRoute) ResendOTP(c *fiber.Ctx) error {
	var req model.ResendOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	result, err := d.authService.ResendOTP(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": result.Message,
	})
}

// Login — POST /api/v1/auth/login
func (d *AuthRoute) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	result, err := d.authService.Login(&req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Login berhasil",
		"data":    result,
	})
}

// GetProfile — GET /api/v1/auth/profile
// Mengambil data profil lengkap user dari database (bukan dari token)
func (d *AuthRoute) GetProfile(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Token tidak valid atau sesi habis",
		})
	}

	profile, err := d.authService.GetProfile(userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Profil berhasil diambil",
		"data":    profile,
	})
}

// UpdateProfile — PUT /api/v1/auth/profile
// Memperbarui nama dan nomor telepon user
func (d *AuthRoute) UpdateProfile(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Token tidak valid atau sesi habis",
		})
	}

	var req model.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	profile, err := d.authService.UpdateProfile(userID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Profil berhasil diperbarui",
		"data":    profile,
	})
}

// ChangePassword — PUT /api/v1/auth/change-password
// Mengganti password dengan verifikasi password lama terlebih dahulu
func (d *AuthRoute) ChangePassword(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "Token tidak valid atau sesi habis",
		})
	}

	var req model.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	if err := d.authService.ChangePassword(userID, &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Password berhasil diperbarui",
	})
}

// Logout — POST /api/v1/auth/logout
// Menginvalidasi token JWT yang sedang dipakai agar tidak bisa digunakan lagi
func (d *AuthRoute) Logout(c *fiber.Ctx) error {
	// Ambil token dari header Authorization
	authHeader := c.Get("Authorization")
	if len(authHeader) < 8 || authHeader[:7] != "Bearer " {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Token tidak ditemukan di header Authorization",
		})
	}
	token := authHeader[7:]

	if err := d.authService.Logout(token); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Logout berhasil, token telah dinonaktifkan",
	})
}
