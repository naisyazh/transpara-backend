package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/transpara/backend/app/model"
)

type otpRepository struct {
	db *sql.DB
}

// NewOTPRepository membuat instance otpRepository baru.
func NewOTPRepository(db *sql.DB) model.OTPRepository {
	return &otpRepository{db: db}
}

// Save menyimpan OTP token baru ke database.
func (r *otpRepository) Save(otp *model.OTPToken) (*model.OTPToken, error) {
	query := `
		INSERT INTO otp_tokens (user_id, otp_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id`

	err := r.db.QueryRow(
		query,
		otp.UserID,
		otp.OTPHash,
		otp.ExpiresAt,
	).Scan(&otp.ID)

	if err != nil {
		return nil, fmt.Errorf("gagal menyimpan OTP: %w", err)
	}

	return otp, nil
}

// FindActiveByUserID mencari OTP yang masih aktif.
func (r *otpRepository) FindActiveByUserID(userID uint64) (*model.OTPToken, error) {
	query := `
		SELECT id, user_id, otp_hash, expires_at, is_used, attempt_count, created_at
		FROM otp_tokens
		WHERE user_id = $1
		  AND is_used = FALSE
		  AND expires_at > CURRENT_TIMESTAMP
		ORDER BY created_at DESC
		LIMIT 1`

	otp := &model.OTPToken{}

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
		return nil, fmt.Errorf("gagal mencari OTP: %w", err)
	}

	return otp, nil
}

// IncrementAttempt menambah hitungan percobaan verifikasi yang salah.
func (r *otpRepository) IncrementAttempt(otpID uint64) error {
	query := `
		UPDATE otp_tokens
		SET attempt_count = attempt_count + 1
		WHERE id = $1`

	_, err := r.db.Exec(query, otpID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui attempt OTP: %w", err)
	}

	return nil
}

// MarkUsed menandai OTP sebagai sudah digunakan.
func (r *otpRepository) MarkUsed(otpID uint64) error {
	query := `
		UPDATE otp_tokens
		SET is_used = TRUE
		WHERE id = $1`

	_, err := r.db.Exec(query, otpID)
	if err != nil {
		return fmt.Errorf("gagal menandai OTP sebagai used: %w", err)
	}

	return nil
}

// DeleteByUserID menghapus semua OTP milik user.
func (r *otpRepository) DeleteByUserID(userID uint64) error {
	query := `DELETE FROM otp_tokens WHERE user_id = $1`

	_, err := r.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("gagal menghapus OTP lama: %w", err)
	}

	return nil
}