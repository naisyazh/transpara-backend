package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/transpara/backend/app/model"
)

type refreshTokenRepository struct {
	db *sql.DB
}

// NewRefreshTokenRepository membuat instance refreshTokenRepository baru.
func NewRefreshTokenRepository(db *sql.DB) model.RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

// Save menyimpan refresh token baru ke database.
func (r *refreshTokenRepository) Save(userID uint64, token string, expiredAt time.Time) error {
	query := `INSERT INTO refresh_tokens (user_id, token, expired_at) VALUES (?, ?, ?)`
	_, err := r.db.Exec(query, userID, token, expiredAt)
	if err != nil {
		return fmt.Errorf("gagal menyimpan refresh token: %w", err)
	}
	return nil
}

// FindByToken mencari refresh token berdasarkan nilai token.
func (r *refreshTokenRepository) FindByToken(token string) (*model.RefreshToken, error) {
	query := `
		SELECT id, user_id, token, expired_at, is_used, created_at
		FROM refresh_tokens
		WHERE token = ?
		LIMIT 1`

	rt := &model.RefreshToken{}
	err := r.db.QueryRow(query, token).Scan(
		&rt.ID,
		&rt.UserID,
		&rt.Token,
		&rt.ExpiredAt,
		&rt.IsUsed,
		&rt.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("refresh token tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mencari refresh token: %w", err)
	}

	return rt, nil
}

// MarkUsed menandai refresh token sebagai sudah dipakai.
func (r *refreshTokenRepository) MarkUsed(id uint64) error {
	query := `UPDATE refresh_tokens SET is_used = 1 WHERE id = ?`
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("gagal memperbarui status refresh token: %w", err)
	}
	return nil
}

// DeleteByUserID menghapus semua refresh token milik user.
// Dipanggil saat logout agar semua sesi aktif diakhiri.
func (r *refreshTokenRepository) DeleteByUserID(userID uint64) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = ?`
	_, err := r.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("gagal menghapus refresh token: %w", err)
	}
	return nil
}
