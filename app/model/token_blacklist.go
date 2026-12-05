package model

import "time"

// TokenBlacklist menyimpan token JWT yang sudah di-logout.
// Token yang ada di tabel ini tidak boleh diterima oleh middleware.
type TokenBlacklist struct {
	ID        uint64    `json:"id"`
	Token     string    `json:"token"`
	ExpiredAt time.Time `json:"expired_at"`
	CreatedAt time.Time `json:"created_at"`
}

// TokenBlacklistRepository adalah kontrak operasi database untuk TokenBlacklist.
type TokenBlacklistRepository interface {
	// Add menambahkan token ke blacklist
	Add(token string, expiredAt time.Time) error
	// IsBlacklisted mengecek apakah token sudah ada di blacklist
	IsBlacklisted(token string) (bool, error)
	// DeleteExpired menghapus token yang sudah expired dari tabel
	DeleteExpired() error
}
