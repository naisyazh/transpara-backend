package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/transpara/backend/app/model"
)

type tokenBlacklistRepository struct {
	db *sql.DB
}

// NewTokenBlacklistRepository membuat instance tokenBlacklistRepository baru.
func NewTokenBlacklistRepository(db *sql.DB) model.TokenBlacklistRepository {
	return &tokenBlacklistRepository{db: db}
}

// Add menambahkan token ke blacklist.
func (r *tokenBlacklistRepository) Add(token string, expiredAt time.Time) error {
	query := `INSERT INTO token_blacklist (token, expired_at) VALUES (?, ?)`
	_, err := r.db.Exec(query, token, expiredAt)
	if err != nil {
		return fmt.Errorf("gagal menambahkan token ke blacklist: %w", err)
	}
	return nil
}

// IsBlacklisted mengecek apakah token sudah ada di blacklist.
func (r *tokenBlacklistRepository) IsBlacklisted(token string) (bool, error) {
	query := `SELECT COUNT(*) FROM token_blacklist WHERE token = ? AND expired_at > NOW()`
	var count int
	err := r.db.QueryRow(query, token).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("gagal mengecek blacklist: %w", err)
	}
	return count > 0, nil
}

// DeleteExpired menghapus token yang sudah expired dari tabel.
// Dipanggil secara periodik untuk menjaga ukuran tabel tetap kecil.
func (r *tokenBlacklistRepository) DeleteExpired() error {
	query := `DELETE FROM token_blacklist WHERE expired_at <= NOW()`
	_, err := r.db.Exec(query)
	if err != nil {
		return fmt.Errorf("gagal menghapus token expired: %w", err)
	}
	return nil
}
