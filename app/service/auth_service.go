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

// AuthService adalah kontrak untuk semua use case autentikasi.
type AuthService interface {
	Register(req *model.RegisterRequest) (*RegisterResult, error)
	VerifyOTP(req *model.VerifyOTPRequest) (*model.UserResponse, error)
	ResendOTP(req *model.ResendOTPRequest) (*ResendResult, error)
	Login(req *model.LoginRequest) (*model.LoginResponse, error)

	GetProfile(userID uint64) (*model.UserResponse, error)
	UpdateProfile(userID uint64, req *model.UpdateProfileRequest) (*model.UserResponse, error)
	ChangePassword(userID uint64, req *model.ChangePasswordRequest) error

	Logout(tokenString string) error
	RefreshToken(req *model.RefreshTokenRequest) (*model.TokenPairResponse, error)

	// Forgot Password dan Reset Password
	ForgotPassword(req *model.ForgotPasswordRequest) error
	ResetPassword(req *model.ResetPasswordRequest) error
}

// RegisterResult adalah hasil dari Register.
type RegisterResult struct {
	User    *model.UserResponse `json:"user"`
	Message string              `json:"message"`
}

// ResendResult adalah hasil dari ResendOTP.
type ResendResult struct {
	Message string `json:"message"`
}

// authService adalah implementasi konkret AuthService.
type authService struct {
	userRepo             model.UserRepository
	otpRepo              model.OTPRepository
	loginAttemptRepo     model.LoginAttemptRepository
	tokenBlacklistRepo   model.TokenBlacklistRepository
	refreshTokenRepo     model.RefreshTokenRepository
	passwordResetOTPRepo model.PasswordResetOTPRepository
	jwtHelper            *helper.JWTHelper
	emailService         *email.EmailService
	validate             *validator.Validate
}

// NewAuthService membuat instance authService baru.
func NewAuthService(
	userRepo model.UserRepository,
	otpRepo model.OTPRepository,
	loginAttemptRepo model.LoginAttemptRepository,
	tokenBlacklistRepo model.TokenBlacklistRepository,
	refreshTokenRepo model.RefreshTokenRepository,
	passwordResetOTPRepo model.PasswordResetOTPRepository,
	jwtHelper *helper.JWTHelper,
	emailService *email.EmailService,
) AuthService {
	return &authService{
		userRepo:             userRepo,
		otpRepo:              otpRepo,
		loginAttemptRepo:     loginAttemptRepo,
		tokenBlacklistRepo:   tokenBlacklistRepo,
		refreshTokenRepo:     refreshTokenRepo,
		passwordResetOTPRepo: passwordResetOTPRepo,
		jwtHelper:            jwtHelper,
		emailService:         emailService,
		validate:             validator.New(),
	}
}

// ============================================================
// REGISTER
// ============================================================

func (uc *authService) Register(req *model.RegisterRequest) (*RegisterResult, error) {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	existing, _ := uc.userRepo.FindByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("email sudah terdaftar, gunakan email lain")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, errors.New("gagal memproses password, coba lagi")
	}

	newUser := &model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
	}

	savedUser, err := uc.userRepo.Save(newUser)
	if err != nil {
		return nil, err
	}

	otpCode, err := generateOTP()
	if err != nil {
		return nil, errors.New("gagal membuat OTP, coba lagi")
	}

	if err := uc.saveOTP(savedUser.ID, otpCode); err != nil {
		return nil, err
	}

	if err := uc.emailService.SendOTP(
		savedUser.Email,
		savedUser.Name,
		otpCode,
	); err != nil {
		return nil, fmt.Errorf(
			"gagal mengirim email OTP ke %s, coba lagi",
			savedUser.Email,
		)
	}

	return &RegisterResult{
		User:    savedUser.ToResponse(),
		Message: fmt.Sprintf("Registrasi berhasil. Kode OTP telah dikirim ke %s", savedUser.Email),
	}, nil
}

// ============================================================
// VERIFY OTP
// ============================================================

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
			otpToken.AttemptCount,
			model.OTPMaxAttempt,
		)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(otpToken.OTPHash),
		[]byte(req.OTP),
	); err != nil {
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

	go func() {
		_ = uc.emailService.SendWelcome(updatedUser.Email, updatedUser.Name)
	}()

	return updatedUser.ToResponse(), nil
}

// ============================================================
// RESEND OTP
// ============================================================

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

	if err := uc.otpRepo.DeleteByUserID(user.ID); err != nil {
		return nil, errors.New("gagal menghapus OTP lama, coba lagi")
	}

	otpCode, err := generateOTP()
	if err != nil {
		return nil, errors.New("gagal membuat OTP baru, coba lagi")
	}

	if err := uc.saveOTP(user.ID, otpCode); err != nil {
		return nil, err
	}

	if err := uc.emailService.SendOTP(user.Email, user.Name, otpCode); err != nil {
		return nil, fmt.Errorf("gagal mengirim email OTP ke %s, coba lagi", user.Email)
	}

	return &ResendResult{
		Message: fmt.Sprintf("OTP baru telah dikirim ke %s", user.Email),
	}, nil
}

// ============================================================
// LOGIN
// ============================================================

func (uc *authService) Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return nil, errors.New(buildValidationMessage(ve[0]))
		}
		return nil, errors.New("input tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	attempt, err := uc.loginAttemptRepo.FindByEmail(req.Email)
	if err == nil && attempt.BlockedUntil != nil &&
		time.Now().Before(*attempt.BlockedUntil) {
		remaining := time.Until(*attempt.BlockedUntil).Round(time.Second)
		return nil, fmt.Errorf(
			"akun diblokir sementara karena terlalu banyak percobaan gagal, coba lagi dalam %s",
			remaining,
		)
	}

	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		_ = uc.loginAttemptRepo.IncrementAttempt(req.Email)
		return nil, errors.New("email atau password salah")
	}

	if !user.IsVerified {
		return nil, errors.New("akun belum diverifikasi, periksa email Anda untuk kode OTP")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	); err != nil {
		_ = uc.loginAttemptRepo.IncrementAttempt(req.Email)

		newAttempt, _ := uc.loginAttemptRepo.FindByEmail(req.Email)
		if newAttempt != nil && newAttempt.Attempts >= model.LoginMaxAttempt {
			blockedUntil := time.Now().Add(model.LoginBlockDuration)
			_ = uc.loginAttemptRepo.BlockEmail(req.Email, blockedUntil)

			return nil, fmt.Errorf(
				"terlalu banyak percobaan gagal, akun diblokir selama %s",
				model.LoginBlockDuration,
			)
		}

		return nil, errors.New("email atau password salah")
	}

	_ = uc.loginAttemptRepo.ResetAttempt(req.Email)

	token, err := uc.jwtHelper.GenerateToken(user.ID, user.Name, user.Email)
	if err != nil {
		return nil, errors.New("gagal membuat token, coba lagi")
	}

	refreshToken, err := uc.jwtHelper.GenerateRefreshToken()
	if err != nil {
		return nil, errors.New("gagal membuat refresh token, coba lagi")
	}

	expiredAt := time.Now().Add(model.RefreshTokenExpiredDay)
	if err := uc.refreshTokenRepo.Save(user.ID, refreshToken, expiredAt); err != nil {
		return nil, errors.New("gagal menyimpan refresh token, coba lagi")
	}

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

// ============================================================
// FORGOT PASSWORD
// ============================================================

func (uc *authService) ForgotPassword(req *model.ForgotPasswordRequest) error {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return errors.New(buildValidationMessage(ve[0]))
		}
		return errors.New("input tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		// Tidak memberi tahu apakah email terdaftar atau tidak.
		return nil
	}

	if !user.IsVerified {
		return nil
	}

	// Hapus OTP reset password sebelumnya.
	if err := uc.passwordResetOTPRepo.DeleteByUserID(user.ID); err != nil {
		return errors.New("gagal memproses permintaan reset password")
	}

	// Buat OTP baru.
	otpCode, err := generateOTP()
	if err != nil {
		return errors.New("gagal membuat OTP reset password")
	}

	// Hash OTP sebelum disimpan.
	otpHash, err := bcrypt.GenerateFromPassword(
		[]byte(otpCode),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return errors.New("gagal memproses OTP reset password")
	}

	resetOTP := &model.PasswordResetOTP{
		UserID:       user.ID,
		OTPHash:      string(otpHash),
		ExpiresAt:    time.Now().Add(model.PasswordResetOTPExpiry),
		IsUsed:       false,
		AttemptCount: 0,
	}

	if err := uc.passwordResetOTPRepo.Save(resetOTP); err != nil {
		return errors.New("gagal menyimpan OTP reset password")
	}

	// Kirim OTP ke email.
	if err := uc.emailService.SendPasswordResetOTP(
		user.Email,
		user.Name,
		otpCode,
	); err != nil {
		return errors.New("gagal mengirim email reset password, coba lagi")
	}

	return nil
}

// ============================================================
// RESET PASSWORD
// ============================================================

func (uc *authService) ResetPassword(req *model.ResetPasswordRequest) error {
	if err := uc.validate.Struct(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return errors.New(buildValidationMessage(ve[0]))
		}
		return errors.New("input tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		return errors.New("email atau OTP tidak valid")
	}

	if !user.IsVerified {
		return errors.New("akun belum diverifikasi")
	}

	// Cari OTP reset password yang masih aktif.
	otpToken, err := uc.passwordResetOTPRepo.FindActiveByUserID(user.ID)
	if err != nil {
		return errors.New("OTP tidak ditemukan atau sudah kadaluarsa, silakan minta OTP baru")
	}

	// Cek batas percobaan OTP.
	if otpToken.AttemptCount >= model.PasswordResetOTPMaxAttempt {
		return errors.New("terlalu banyak percobaan salah, silakan minta OTP baru")
	}

	// Cocokkan OTP dengan hash di database.
	if err := bcrypt.CompareHashAndPassword(
		[]byte(otpToken.OTPHash),
		[]byte(req.OTP),
	); err != nil {
		_ = uc.passwordResetOTPRepo.IncrementAttempt(otpToken.ID)

		remaining := model.PasswordResetOTPMaxAttempt - (otpToken.AttemptCount + 1)

		return fmt.Errorf("OTP salah, sisa percobaan: %d", remaining)
	}

	// Hash password baru.
	newHash, err := bcrypt.GenerateFromPassword(
		[]byte(req.NewPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return errors.New("gagal memproses password baru")
	}

	// Perbarui password user.
	if err := uc.userRepo.UpdatePassword(user.ID, string(newHash)); err != nil {
		return errors.New("gagal memperbarui password, coba lagi")
	}

	// Tandai OTP sebagai sudah digunakan.
	if err := uc.passwordResetOTPRepo.MarkUsed(otpToken.ID); err != nil {
		return errors.New("password berhasil diperbarui, tetapi gagal menonaktifkan OTP")
	}

	// Hapus refresh token lama agar sesi lama tidak tetap aktif.
	// Penghapusan ini bergantung pada dukungan method repository.
	// Tidak dilakukan di sini karena interface RefreshTokenRepository
	// yang tersedia belum diketahui memiliki method penghapusan massal.

	return nil
}

// ============================================================
// HELPER OTP
// ============================================================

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
	otpHash, err := bcrypt.GenerateFromPassword(
		[]byte(otpCode),
		bcrypt.DefaultCost,
	)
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
		if field == "password" || field == "newpassword" {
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

// ============================================================
// GET PROFILE
// ============================================================

func (uc *authService) GetProfile(userID uint64) (*model.UserResponse, error) {
	user, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}

	return user.ToResponse(), nil
}

// ============================================================
// UPDATE PROFILE
// ============================================================

func (uc *authService) UpdateProfile(
	userID uint64,
	req *model.UpdateProfileRequest,
) (*model.UserResponse, error) {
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

// ============================================================
// CHANGE PASSWORD
// ============================================================

func (uc *authService) ChangePassword(
	userID uint64,
	req *model.ChangePasswordRequest,
) error {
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

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.OldPassword),
	); err != nil {
		return errors.New("password lama tidak sesuai")
	}

	newHash, err := bcrypt.GenerateFromPassword(
		[]byte(req.NewPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return errors.New("gagal memproses password baru, coba lagi")
	}

	if err := uc.userRepo.UpdatePassword(userID, string(newHash)); err != nil {
		return errors.New("gagal memperbarui password, coba lagi")
	}

	return nil
}

// ============================================================
// LOGOUT
// ============================================================

func (uc *authService) Logout(tokenString string) error {
	claims, err := uc.jwtHelper.VerifyToken(tokenString)
	if err != nil {
		return errors.New("token tidak valid")
	}

	expiredAt := claims.ExpiresAt.Time

	if err := uc.tokenBlacklistRepo.Add(tokenString, expiredAt); err != nil {
		return errors.New("gagal melakukan logout, coba lagi")
	}

	_ = uc.tokenBlacklistRepo.DeleteExpired()

	return nil
}

// ============================================================
// REFRESH TOKEN
// ============================================================

func (uc *authService) RefreshToken(
	req *model.RefreshTokenRequest,
) (*model.TokenPairResponse, error) {
	if err := uc.validate.Struct(req); err != nil {
		return nil, errors.New("refresh token wajib diisi")
	}

	rt, err := uc.refreshTokenRepo.FindByToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("refresh token tidak valid")
	}

	if rt.IsUsed {
		return nil, errors.New("refresh token sudah digunakan, silakan login ulang")
	}

	if time.Now().After(rt.ExpiredAt) {
		return nil, errors.New("refresh token sudah kadaluarsa, silakan login ulang")
	}

	user, err := uc.userRepo.FindByID(rt.UserID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}

	if err := uc.refreshTokenRepo.MarkUsed(rt.ID); err != nil {
		return nil, errors.New("gagal memproses refresh token")
	}

	newAccessToken, err := uc.jwtHelper.GenerateToken(
		user.ID,
		user.Name,
		user.Email,
	)
	if err != nil {
		return nil, errors.New("gagal membuat token baru, coba lagi")
	}

	newRefreshToken, err := uc.jwtHelper.GenerateRefreshToken()
	if err != nil {
		return nil, errors.New("gagal membuat refresh token baru, coba lagi")
	}

	expiredAt := time.Now().Add(model.RefreshTokenExpiredDay)

	if err := uc.refreshTokenRepo.Save(user.ID, newRefreshToken, expiredAt); err != nil {
		return nil, errors.New("gagal menyimpan refresh token baru")
	}

	return &model.TokenPairResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
	}, nil
}
