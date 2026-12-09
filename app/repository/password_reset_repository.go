package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/transpara/backend/app/model"
)

type passwordResetRepository struct {
	db *sql.DB
}

// NewPasswordResetRepository membuat instance passwordResetRepository baru.
func NewPasswordResetRepository(db *sql.DB) model.PasswordResetRepository {
	return &passwordResetRepository{db: db}
}

// Save menyimpan OTP reset password baru ke database.
func (r *passwordResetRepository) Save(email, otpHash string, expiredAt time.Time) error {
	query := `INSERT INTO password_resets (email, otp_hash, expired_at) VALUES (?, ?, ?)`
	_, err := r.db.Exec(query, email, otpHash, expiredAt)
	if err != nil {
		return fmt.Errorf("gagal menyimpan OTP reset: %w", err)
	}
	return nil
}

// FindActiveByEmail mencari OTP reset yang masih aktif berdasarkan email.
func (r *passwordResetRepository) FindActiveByEmail(email string) (*model.PasswordReset, error) {
	query := `
		SELECT id, email, otp_hash, expired_at, is_used, created_at
		FROM password_resets
		WHERE email = ? AND is_used = 0 AND expired_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1`

	pr := &model.PasswordReset{}
	err := r.db.QueryRow(query, email).Scan(
		&pr.ID,
		&pr.Email,
		&pr.OTPHash,
		&pr.ExpiredAt,
		&pr.IsUsed,
		&pr.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("OTP tidak ditemukan atau sudah kadaluarsa")
		}
		return nil, fmt.Errorf("gagal mencari OTP reset: %w", err)
	}

	return pr, nil
}

// MarkUsed menandai OTP reset sebagai sudah dipakai.
func (r *passwordResetRepository) MarkUsed(id uint64) error {
	query := `UPDATE password_resets SET is_used = 1 WHERE id = ?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("gagal memperbarui status OTP reset: %w", err)
	}
	return nil
}

// DeleteByEmail menghapus semua OTP reset milik email tertentu.
func (r *passwordResetRepository) DeleteByEmail(email string) error {
	query := `DELETE FROM password_resets WHERE email = ?`
	_, err := r.db.Exec(query, email)
	if err != nil {
		return fmt.Errorf("gagal menghapus OTP reset: %w", err)
	}
	return nil
}
