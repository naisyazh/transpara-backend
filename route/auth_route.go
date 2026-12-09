package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/app/service"
)

// AuthRoute menerima semua request HTTP untuk modul autentikasi.
type AuthRoute struct {
	authService service.AuthService
}

func NewAuthRoute(authService service.AuthService) *AuthRoute {
	return &AuthRoute{authService: authService}
}

// Register godoc
// @Summary Register user
// @Description Mendaftarkan akun pengguna baru.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body model.RegisterRequest true "Data registrasi"
// @Success 201 {object} map[string]interface{} "Registrasi berhasil"
// @Failure 400 {object} map[string]interface{} "Request tidak valid atau registrasi gagal"
// @Router /auth/register [post]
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

// VerifyOTP godoc
// @Summary Verifikasi OTP
// @Description Memverifikasi kode OTP untuk mengaktifkan akun pengguna.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body model.VerifyOTPRequest true "Data verifikasi OTP"
// @Success 200 {object} map[string]interface{} "Verifikasi berhasil"
// @Failure 400 {object} map[string]interface{} "Verifikasi gagal"
// @Router /auth/verify-otp [post]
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

// ResendOTP godoc
// @Summary Kirim ulang OTP
// @Description Mengirim ulang kode OTP untuk verifikasi akun.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body model.ResendOTPRequest true "Data permintaan OTP"
// @Success 200 {object} map[string]interface{} "OTP berhasil dikirim"
// @Failure 400 {object} map[string]interface{} "Permintaan gagal"
// @Router /auth/resend-otp [post]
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

// Login godoc
// @Summary Login user
// @Description Login menggunakan email dan password untuk mendapatkan JWT.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "Data login"
// @Success 200 {object} map[string]interface{} "Login berhasil"
// @Failure 401 {object} map[string]interface{} "Login gagal"
// @Router /auth/login [post]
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

// GetProfile godoc
// @Summary Ambil profil user
// @Description Mengambil data profil lengkap pengguna dari database.
// @Tags Authentication
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{} "Profil berhasil diambil"
// @Failure 401 {object} map[string]interface{} "Token tidak valid"
// @Failure 404 {object} map[string]interface{} "Profil tidak ditemukan"
// @Router /auth/profile [get]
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

// UpdateProfile godoc
// @Summary Perbarui profil user
// @Description Memperbarui nama dan nomor telepon pengguna.
// @Tags Authentication
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.UpdateProfileRequest true "Data profil baru"
// @Success 200 {object} map[string]interface{} "Profil berhasil diperbarui"
// @Failure 400 {object} map[string]interface{} "Request tidak valid"
// @Failure 401 {object} map[string]interface{} "Token tidak valid"
// @Router /auth/profile [put]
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

// ChangePassword godoc
// @Summary Ganti password
// @Description Mengganti password dengan verifikasi password lama.
// @Tags Authentication
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.ChangePasswordRequest true "Data perubahan password"
// @Success 200 {object} map[string]interface{} "Password berhasil diperbarui"
// @Failure 400 {object} map[string]interface{} "Perubahan password gagal"
// @Failure 401 {object} map[string]interface{} "Token tidak valid"
// @Router /auth/change-password [put]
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

// Logout godoc
// @Summary Logout user
// @Description Menonaktifkan token JWT yang sedang digunakan.
// @Tags Authentication
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{} "Logout berhasil"
// @Failure 400 {object} map[string]interface{} "Token tidak ditemukan atau logout gagal"
// @Failure 401 {object} map[string]interface{} "Token tidak valid"
// @Router /auth/logout [post]
func (d *AuthRoute) Logout(c *fiber.Ctx) error {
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

// RefreshToken godoc
// @Summary Refresh access token
// @Description Memperbarui access token menggunakan refresh token yang masih valid. Refresh token lama akan diganti dengan token baru.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body model.RefreshTokenRequest true "Data refresh token"
// @Success 200 {object} map[string]interface{} "Token berhasil diperbarui"
// @Failure 400 {object} map[string]interface{} "Format request tidak valid"
// @Failure 401 {object} map[string]interface{} "Refresh token tidak valid atau kadaluarsa"
// @Router /auth/refresh [post]
func (d *AuthRoute) RefreshToken(c *fiber.Ctx) error {
	var req model.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	result, err := d.authService.RefreshToken(&req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Token berhasil diperbarui",
		"data":    result,
	})
}

// ============================================================
// FORGOT PASSWORD
// ============================================================

// ForgotPassword godoc
// @Summary Meminta OTP reset password
// @Description Mengirim kode OTP reset password ke email pengguna yang terdaftar.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body model.ForgotPasswordRequest true "Email pengguna"
// @Success 200 {object} map[string]interface{} "Permintaan reset password berhasil diproses"
// @Failure 400 {object} map[string]interface{} "Permintaan tidak valid"
// @Router /auth/forgot-password [post]
func (d *AuthRoute) ForgotPassword(c *fiber.Ctx) error {
	var req model.ForgotPasswordRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	if err := d.authService.ForgotPassword(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Jika email terdaftar, instruksi reset password akan dikirim ke email Anda",
	})
}

// ============================================================
// RESET PASSWORD
// ============================================================

// ResetPassword godoc
// @Summary Reset password
// @Description Memperbarui password menggunakan OTP reset password yang dikirim ke email.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body model.ResetPasswordRequest true "Email, OTP, dan password baru"
// @Success 200 {object} map[string]interface{} "Password berhasil direset"
// @Failure 400 {object} map[string]interface{} "OTP atau data tidak valid"
// @Router /auth/reset-password [post]
func (d *AuthRoute) ResetPassword(c *fiber.Ctx) error {
	var req model.ResetPasswordRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format request tidak valid, pastikan body berupa JSON",
		})
	}

	if err := d.authService.ResetPassword(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Password berhasil direset. Silakan login menggunakan password baru.",
	})
}
