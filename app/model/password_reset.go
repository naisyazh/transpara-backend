package model

import "time"

// PasswordReset menyimpan OTP yang dikirim ke email untuk reset password.
type PasswordReset struct {
	ID        uint64    `json:"id"`
	Email     string    `json:"email"`
	OTPHash   string    `json:"-"`
	ExpiredAt time.Time `json:"expired_at"`
	IsUsed    bool      `json:"is_used"`
	CreatedAt time.Time `json:"created_at"`
}

const (
	// PasswordResetExpired adalah masa berlaku OTP reset password (10 menit)
	PasswordResetExpired = 10 * time.Minute
)

// PasswordResetRepository adalah kontrak operasi database untuk PasswordReset.
type PasswordResetRepository interface {
	// Save menyimpan OTP reset password baru
	Save(email, otpHash string, expiredAt time.Time) error
	// FindActiveByEmail mencari OTP reset yang masih aktif berdasarkan email
	FindActiveByEmail(email string) (*PasswordReset, error)
	// MarkUsed menandai OTP sebagai sudah dipakai
	MarkUsed(id uint64) error
	// DeleteByEmail menghapus semua OTP reset milik email tertentu
	DeleteByEmail(email string) error
}

// ForgotPasswordRequest — body untuk meminta OTP reset password
type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// ResetPasswordRequest — body untuk konfirmasi reset password dengan OTP
type ResetPasswordRequest struct {
	Email       string `json:"email"        validate:"required,email"`
	OTP         string `json:"otp"          validate:"required,len=6"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}
