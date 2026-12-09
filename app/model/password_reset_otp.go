package model

import "time"

type PasswordResetOTP struct {
	ID           uint64
	UserID       uint64
	OTPHash      string
	ExpiresAt    time.Time
	IsUsed       bool
	AttemptCount int
	CreatedAt    time.Time
}

type PasswordResetOTPRepository interface {
	Save(otp *PasswordResetOTP) error
	FindActiveByUserID(userID uint64) (*PasswordResetOTP, error)
	IncrementAttempt(id uint64) error
	MarkUsed(id uint64) error
	DeleteByUserID(userID uint64) error
}

const (
	PasswordResetOTPMaxAttempt = 5
	PasswordResetOTPExpiry     = 5 * time.Minute
)
// ForgotPasswordRequest — body untuk POST /auth/forgot-password.
type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// ResetPasswordRequest — body untuk POST /auth/reset-password.
type ResetPasswordRequest struct {
	Email       string `json:"email" validate:"required,email"`
	OTP         string `json:"otp" validate:"required,len=6"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}
