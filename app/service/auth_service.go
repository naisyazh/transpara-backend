package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/transpara/backend/app/model"
	"github.com/transpara/backend/helper"
	"github.com/transpara/backend/helper/email"
	"golang.org/x/crypto/bcrypt"
)

// AuthService adalah kontrak (interface) untuk semua use case autentikasi.
type AuthService interface {
	Register(req *model.RegisterRequest) (*RegisterResult, error)
	VerifyOTP(req *model.VerifyOTPRequest) (*model.UserResponse, error)
	ResendOTP(req *model.ResendOTPRequest) (*ResendResult, error)
	Login(req *model.LoginRequest) (*model.LoginResponse, error)
	// GetProfile mengambil data profil user berdasarkan ID dari token
	GetProfile(userID uint64) (*model.UserResponse, error)
	// UpdateProfile memperbarui nama dan nomor telepon user
	UpdateProfile(userID uint64, req *model.UpdateProfileRequest) (*model.UserResponse, error)
	// ChangePassword mengganti password dengan verifikasi password lama
	ChangePassword(userID uint64, req *model.ChangePasswordRequest) error
	// Logout menginvalidasi token dengan blacklist
	Logout(tokenString string) error
	// RefreshToken memperbarui access token menggunakan refresh token
	RefreshToken(req *model.RefreshTokenRequest) (*model.TokenPairResponse, error)
	// ForgotPassword mengirim OTP reset password ke email user
	ForgotPassword(req *model.ForgotPasswordRequest) error
	// ResetPassword mengonfirmasi OTP dan mengganti password baru
	ResetPassword(req *model.ResetPasswordRequest) error
}

// RegisterResult adalah hasil dari Register.
// OTPCode dikosongkan setelah email dikirim — tidak dikirim ke client.
type RegisterResult struct {
	User    *model.UserResponse `json:"user"`
	Message string              `json:"message"`
}

// ResendResult adalah hasil dari ResendOTP.
type ResendResult struct {
	Message string `json:"message"`
}

// authService adalah implementasi konkret dari AuthService.
type authService struct {
	userRepo             model.UserRepository
	otpRepo              model.OTPRepository
	loginAttemptRepo     model.LoginAttemptRepository
	tokenBlacklistRepo   model.TokenBlacklistRepository
	refreshTokenRepo     model.RefreshTokenRepository
	passwordResetRepo    model.PasswordResetRepository
	jwtHelper            *helper.JWTHelper
	emailService         *email.EmailService
	validate             *validator.Validate
}

// NewAuthService membuat instance authService baru (dependency injection).
func NewAuthService(
	userRepo model.UserRepository,
	otpRepo model.OTPRepository,
	loginAttemptRepo model.LoginAttemptRepository,
	tokenBlacklistRepo model.TokenBlacklistRepository,
	refreshTokenRepo model.RefreshTokenRepository,
	passwordResetRepo model.PasswordResetRepository,
	jwtHelper *helper.JWTHelper,
	emailService *email.EmailService,
) AuthService {
	return &authService{
		userRepo:           userRepo,
		otpRepo:            otpRepo,
		loginAttemptRepo:   loginAttemptRepo,
		tokenBlacklistRepo: tokenBlacklistRepo,
		refreshTokenRepo:   refreshTokenRepo,
		passwordResetRepo:  passwordResetRepo,
		jwtHelper:          jwtHelper,
		emailService:       emailService,
		validate:           validator.New(),
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Register — daftarkan user baru, buat OTP, kirim ke email
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) Register(req *model.RegisterRequest) (*RegisterResult, error) {
	// 1. Validasi input
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	// 2. Cek email belum terdaftar
	existing, _ := uc.userRepo.FindByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("email sudah terdaftar, gunakan email lain")
	}

	// 3. Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("gagal memproses password, coba lagi")
	}

	// 4. Simpan user baru (is_verified = 0 secara default)
	newUser := &model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
	}
	savedUser, err := uc.userRepo.Save(newUser)
	if err != nil {
		return nil, err
	}

	// 5. Generate OTP 6 digit
	otpCode, err := generateOTP()
	if err != nil {
		return nil, errors.New("gagal membuat OTP, coba lagi")
	}

	// 6. Hash OTP dan simpan ke database
	if err := uc.saveOTP(savedUser.ID, otpCode); err != nil {
		return nil, err
	}

	// 7. Kirim OTP ke email user — OTP TIDAK dikembalikan ke response API
	if err := uc.emailService.SendOTP(savedUser.Email, savedUser.Name, otpCode); err != nil {
		// Jika gagal kirim email, hapus user yang baru dibuat agar bisa register ulang
		return nil, fmt.Errorf("gagal mengirim email OTP ke %s, coba lagi", savedUser.Email)
	}

	return &RegisterResult{
		User:    savedUser.ToResponse(),
		Message: fmt.Sprintf("Registrasi berhasil. Kode OTP telah dikirim ke %s", savedUser.Email),
	}, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// VerifyOTP — verifikasi OTP yang dimasukkan user
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) VerifyOTP(req *model.VerifyOTPRequest) (*model.UserResponse, error) {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("email tidak terdaftar")
	}

	if user.IsVerified {
		return nil, errors.New("akun sudah terverifikasi, silakan login")
	}

	otpToken, err := uc.otpRepo.FindActiveByUserID(user.ID)
	if err != nil {
		return nil, errors.New("OTP tidak ditemukan atau sudah kadaluarsa, minta OTP baru")
	}

	if otpToken.AttemptCount >= model.OTPMaxAttempt {
		return nil, fmt.Errorf(
			"terlalu banyak percobaan salah (%d/%d), minta OTP baru",
			otpToken.AttemptCount, model.OTPMaxAttempt,
		)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(otpToken.OTPHash), []byte(req.OTP)); err != nil {
		_ = uc.otpRepo.IncrementAttempt(otpToken.ID)
		remaining := model.OTPMaxAttempt - (otpToken.AttemptCount + 1)
		return nil, fmt.Errorf("OTP salah, sisa percobaan: %d", remaining)
	}

	if err := uc.otpRepo.MarkUsed(otpToken.ID); err != nil {
		return nil, errors.New("gagal memproses verifikasi, coba lagi")
	}
	if err := uc.userRepo.UpdateVerified(user.ID); err != nil {
		return nil, errors.New("gagal memperbarui status akun, coba lagi")
	}

	updatedUser, err := uc.userRepo.FindByID(user.ID)
	if err != nil {
		return nil, errors.New("verifikasi berhasil namun gagal mengambil data user")
	}

	// Kirim email selamat datang setelah verifikasi berhasil (non-blocking)
	go func() {
		_ = uc.emailService.SendWelcome(updatedUser.Email, updatedUser.Name)
	}()

	return updatedUser.ToResponse(), nil
}

// ─────────────────────────────────────────────────────────────────────────────
// ResendOTP — kirim ulang OTP baru ke email user
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) ResendOTP(req *model.ResendOTPRequest) (*ResendResult, error) {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("email tidak terdaftar")
	}

	if user.IsVerified {
		return nil, errors.New("akun sudah terverifikasi, silakan login")
	}

	// Hapus semua OTP lama
	if err := uc.otpRepo.DeleteByUserID(user.ID); err != nil {
		return nil, errors.New("gagal menghapus OTP lama, coba lagi")
	}

	// Generate dan simpan OTP baru
	otpCode, err := generateOTP()
	if err != nil {
		return nil, errors.New("gagal membuat OTP baru, coba lagi")
	}
	if err := uc.saveOTP(user.ID, otpCode); err != nil {
		return nil, err
	}

	// Kirim OTP ke email — OTP tidak dikembalikan ke response
	if err := uc.emailService.SendOTP(user.Email, user.Name, otpCode); err != nil {
		return nil, fmt.Errorf("gagal mengirim email OTP ke %s, coba lagi", user.Email)
	}

	return &ResendResult{
		Message: fmt.Sprintf("OTP baru telah dikirim ke %s", user.Email),
	}, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Login — autentikasi user dan kembalikan JWT token
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	// Cek apakah email sedang diblokir karena terlalu banyak percobaan gagal
	attempt, err := uc.loginAttemptRepo.FindByEmail(req.Email)
	if err == nil && attempt.BlockedUntil != nil && time.Now().Before(*attempt.BlockedUntil) {
		remaining := time.Until(*attempt.BlockedUntil).Round(time.Second)
		return nil, fmt.Errorf("akun diblokir sementara karena terlalu banyak percobaan gagal, coba lagi dalam %s", remaining)
	}

	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		_ = uc.loginAttemptRepo.IncrementAttempt(req.Email)
		return nil, errors.New("email atau password salah")
	}

	if !user.IsVerified {
		return nil, errors.New("akun belum diverifikasi, periksa email Anda untuk kode OTP")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		_ = uc.loginAttemptRepo.IncrementAttempt(req.Email)

		// Blokir jika sudah mencapai batas maksimal
		newAttempt, _ := uc.loginAttemptRepo.FindByEmail(req.Email)
		if newAttempt != nil && newAttempt.Attempts >= model.LoginMaxAttempt {
			blockedUntil := time.Now().Add(model.LoginBlockDuration)
			_ = uc.loginAttemptRepo.BlockEmail(req.Email, blockedUntil)
			return nil, fmt.Errorf("terlalu banyak percobaan gagal, akun diblokir selama %s", model.LoginBlockDuration)
		}

		return nil, errors.New("email atau password salah")
	}

	// Login berhasil — reset counter percobaan
	_ = uc.loginAttemptRepo.ResetAttempt(req.Email)

	token, err := uc.jwtHelper.GenerateToken(user.ID, user.Name, user.Email)
	if err != nil {
		return nil, errors.New("gagal membuat token, coba lagi")
	}

	// Generate refresh token dan simpan ke database
	refreshToken, err := uc.jwtHelper.GenerateRefreshToken()
	if err != nil {
		return nil, errors.New("gagal membuat refresh token, coba lagi")
	}
	expiredAt := time.Now().Add(model.RefreshTokenExpiredDay)
	_ = uc.refreshTokenRepo.Save(user.ID, refreshToken, expiredAt)

	// Kirim notifikasi email login (non-blocking, tidak ganggu response)
	go func() {
		loginTime := time.Now().Format("02 January 2006, 15:04:05 WIB")
		_ = uc.emailService.SendLoginNotification(user.Email, user.Name, loginTime)
	}()

	return &model.LoginResponse{
		AccessToken:  token,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		User:         *user.ToResponse(),
	}, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Helper functions
// ─────────────────────────────────────────────────────────────────────────────

func generateOTP() (string, error) {
	const digits = "0123456789"
	otp := make([]byte, 6)
	for i := range otp {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		otp[i] = digits[n.Int64()]
	}
	return string(otp), nil
}

func (uc *authService) saveOTP(userID uint64, otpCode string) error {
	otpHash, err := bcrypt.GenerateFromPassword([]byte(otpCode), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("gagal memproses OTP, coba lagi")
	}

	otpToken := &model.OTPToken{
		UserID:    userID,
		OTPHash:   string(otpHash),
		ExpiresAt: time.Now().Add(model.OTPExpiredMinute),
	}

	_, err = uc.otpRepo.Save(otpToken)
	return err
}

func buildValidationMessage(fe validator.FieldError) string {
	field := strings.ToLower(fe.Field())
	switch fe.Tag() {
	case "required":
		return "Field " + field + " wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min":
		if field == "password" {
			return "Password minimal " + fe.Param() + " karakter"
		}
		return "Field " + field + " minimal " + fe.Param() + " karakter"
	case "max":
		return "Field " + field + " maksimal " + fe.Param() + " karakter"
	case "len":
		return "Field " + field + " harus tepat " + fe.Param() + " karakter"
	default:
		return "Field " + field + " tidak valid"
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// GetProfile — ambil data profil user berdasarkan ID
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) GetProfile(userID uint64) (*model.UserResponse, error) {
	user, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}
	return user.ToResponse(), nil
}

// ─────────────────────────────────────────────────────────────────────────────
// UpdateProfile — perbarui nama dan nomor telepon user
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) UpdateProfile(userID uint64, req *model.UpdateProfileRequest) (*model.UserResponse, error) {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)

	if err := uc.userRepo.UpdateProfile(userID, req.Name, req.Phone); err != nil {
		return nil, errors.New("gagal memperbarui profil, coba lagi")
	}

	user, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("profil diperbarui namun gagal mengambil data terbaru")
	}

	return user.ToResponse(), nil
}

// ─────────────────────────────────────────────────────────────────────────────
// ChangePassword — ganti password dengan verifikasi password lama
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) ChangePassword(userID uint64, req *model.ChangePasswordRequest) error {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return errors.New(buildValidationMessage(ve[0]))
		}
		return errors.New("input tidak valid")
	}

	user, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return errors.New("user tidak ditemukan")
	}

	// Verifikasi password lama
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return errors.New("password lama tidak sesuai")
	}

	// Hash password baru
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("gagal memproses password baru, coba lagi")
	}

	if err := uc.userRepo.UpdatePassword(userID, string(newHash)); err != nil {
		return errors.New("gagal memperbarui password, coba lagi")
	}

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Logout — invalidasi token dengan menambahkannya ke blacklist
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) Logout(tokenString string) error {
	claims, err := uc.jwtHelper.VerifyToken(tokenString)
	if err != nil {
		return errors.New("token tidak valid")
	}

	expiredAt := claims.ExpiresAt.Time
	if err := uc.tokenBlacklistRepo.Add(tokenString, expiredAt); err != nil {
		return errors.New("gagal melakukan logout, coba lagi")
	}

	// Bersihkan token expired secara oportunistik
	_ = uc.tokenBlacklistRepo.DeleteExpired()

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// RefreshToken — perbarui access token menggunakan refresh token yang valid
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) RefreshToken(req *model.RefreshTokenRequest) (*model.TokenPairResponse, error) {
	if err := uc.validate.Struct(req); err != nil {
		return nil, errors.New("refresh token wajib diisi")
	}

	// Cari refresh token di database
	rt, err := uc.refreshTokenRepo.FindByToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("refresh token tidak valid")
	}

	// Cek apakah sudah dipakai
	if rt.IsUsed {
		return nil, errors.New("refresh token sudah digunakan, silakan login ulang")
	}

	// Cek apakah sudah kadaluarsa
	if time.Now().After(rt.ExpiredAt) {
		return nil, errors.New("refresh token sudah kadaluarsa, silakan login ulang")
	}

	// Ambil data user
	user, err := uc.userRepo.FindByID(rt.UserID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}

	// Tandai refresh token lama sebagai sudah dipakai (one-time use)
	_ = uc.refreshTokenRepo.MarkUsed(rt.ID)

	// Generate access token baru
	newAccessToken, err := uc.jwtHelper.GenerateToken(user.ID, user.Name, user.Email)
	if err != nil {
		return nil, errors.New("gagal membuat token baru, coba lagi")
	}

	// Generate refresh token baru (token rotation untuk keamanan)
	newRefreshToken, err := uc.jwtHelper.GenerateRefreshToken()
	if err != nil {
		return nil, errors.New("gagal membuat refresh token baru, coba lagi")
	}
	expiredAt := time.Now().Add(model.RefreshTokenExpiredDay)
	_ = uc.refreshTokenRepo.Save(user.ID, newRefreshToken, expiredAt)

	return &model.TokenPairResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
	}, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// ForgotPassword — kirim OTP reset password ke email user
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) ForgotPassword(req *model.ForgotPasswordRequest) error {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return errors.New(buildValidationMessage(ve[0]))
		}
		return errors.New("input tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	// Cek apakah email terdaftar
	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		// Kembalikan pesan umum agar tidak bocorkan apakah email terdaftar
		return nil
	}

	// Hapus OTP lama jika ada
	_ = uc.passwordResetRepo.DeleteByEmail(req.Email)

	// Generate OTP 6 digit
	otpCode, err := generateOTP()
	if err != nil {
		return errors.New("gagal membuat OTP, coba lagi")
	}

	// Hash OTP sebelum disimpan
	otpHash, err := bcrypt.GenerateFromPassword([]byte(otpCode), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("gagal memproses OTP, coba lagi")
	}

	expiredAt := time.Now().Add(model.PasswordResetExpired)
	if err := uc.passwordResetRepo.Save(req.Email, string(otpHash), expiredAt); err != nil {
		return errors.New("gagal menyimpan OTP, coba lagi")
	}

	// Kirim OTP ke email
	if err := uc.emailService.SendPasswordReset(user.Email, user.Name, otpCode); err != nil {
		return fmt.Errorf("gagal mengirim email reset password, coba lagi")
	}

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// ResetPassword — verifikasi OTP dan ganti password baru
// ─────────────────────────────────────────────────────────────────────────────
func (uc *authService) ResetPassword(req *model.ResetPasswordRequest) error {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return errors.New(buildValidationMessage(ve[0]))
		}
		return errors.New("input tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	// Cari OTP reset yang aktif
	pr, err := uc.passwordResetRepo.FindActiveByEmail(req.Email)
	if err != nil {
		return errors.New("OTP tidak valid atau sudah kadaluarsa, minta OTP baru")
	}

	// Verifikasi OTP
	if err := bcrypt.CompareHashAndPassword([]byte(pr.OTPHash), []byte(req.OTP)); err != nil {
		return errors.New("OTP salah, periksa kembali kode yang dikirim ke email Anda")
	}

	// Tandai OTP sebagai sudah dipakai
	_ = uc.passwordResetRepo.MarkUsed(pr.ID)

	// Hash password baru
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("gagal memproses password baru, coba lagi")
	}

	// Update password di database
	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		return errors.New("user tidak ditemukan")
	}

	if err := uc.userRepo.UpdatePassword(user.ID, string(newHash)); err != nil {
		return errors.New("gagal memperbarui password, coba lagi")
	}

	// Hapus semua refresh token agar semua sesi aktif diakhiri
	_ = uc.refreshTokenRepo.DeleteByUserID(user.ID)

	return nil
}
