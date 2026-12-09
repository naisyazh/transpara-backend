
package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/transpara/backend/app/model"
)

type passwordResetOTPRepository struct {
	db *sql.DB
}

func NewPasswordResetOTPRepository(db *sql.DB) model.PasswordResetOTPRepository {
	return &passwordResetOTPRepository{db: db}
}

func (r *passwordResetOTPRepository) Save(otp *model.PasswordResetOTP) error {
	query := `
		INSERT INTO password_reset_otps (user_id, otp_hash, expires_at)
		VALUES ($1, $2, $3)`

	_, err := r.db.Exec(query, otp.UserID, otp.OTPHash, otp.ExpiresAt)
	if err != nil {
		return fmt.Errorf("gagal menyimpan OTP reset password: %w", err)
	}

	return nil
}

func (r *passwordResetOTPRepository) FindActiveByUserID(userID uint64) (*model.PasswordResetOTP, error) {
	query := `
		SELECT id, user_id, otp_hash, expires_at, is_used, attempt_count, created_at
		FROM password_reset_otps
		WHERE user_id = $1
		  AND is_used = FALSE
		  AND expires_at > CURRENT_TIMESTAMP
		ORDER BY created_at DESC
		LIMIT 1`

	otp := &model.PasswordResetOTP{}

	err := r.db.QueryRow(query, userID).Scan(
		&otp.ID,
		&otp.UserID,
		&otp.OTPHash,
		&otp.ExpiresAt,
		&otp.IsUsed,
		&otp.AttemptCount,
		&otp.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("OTP tidak ditemukan atau sudah kadaluarsa")
		}
		return nil, fmt.Errorf("gagal mencari OTP reset password: %w", err)
	}

	return otp, nil
}

func (r *passwordResetOTPRepository) IncrementAttempt(id uint64) error {
	query := `
		UPDATE password_reset_otps
		SET attempt_count = attempt_count + 1
		WHERE id = $1`

	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("gagal memperbarui attempt OTP reset password: %w", err)
	}

	return nil
}

func (r *passwordResetOTPRepository) MarkUsed(id uint64) error {
	query := `
		UPDATE password_reset_otps
		SET is_used = TRUE
		WHERE id = $1`

	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("gagal menandai OTP reset password sebagai used: %w", err)
	}

	return nil
}

func (r *passwordResetOTPRepository) DeleteByUserID(userID uint64) error {
	query := `DELETE FROM password_reset_otps WHERE user_id = $1`

	_, err := r.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("gagal menghapus OTP reset password: %w", err)
	}

	return nil
}
