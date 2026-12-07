package model

import "time"

// RefreshToken menyimpan token yang digunakan untuk memperbarui access token
// tanpa harus login ulang.
type RefreshToken struct {
	ID        uint64    `json:"id"`
	UserID    uint64    `json:"user_id"`
	Token     string    `json:"token"`
	ExpiredAt time.Time `json:"expired_at"`
	IsUsed    bool      `json:"is_used"`
	CreatedAt time.Time `json:"created_at"`
}

const (
	// RefreshTokenExpiredDay adalah masa berlaku refresh token (7 hari)
	RefreshTokenExpiredDay = 7 * 24 * time.Hour
)

// RefreshTokenRepository adalah kontrak operasi database untuk RefreshToken.
type RefreshTokenRepository interface {
	// Save menyimpan refresh token baru ke database
	Save(userID uint64, token string, expiredAt time.Time) error
	// FindByToken mencari refresh token berdasarkan nilai token
	FindByToken(token string) (*RefreshToken, error)
	// MarkUsed menandai refresh token sebagai sudah dipakai
	MarkUsed(id uint64) error
	// DeleteByUserID menghapus semua refresh token milik user
	DeleteByUserID(userID uint64) error
}

// RefreshTokenRequest — body yang dikirim client saat POST /auth/refresh
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// TokenPairResponse — response berisi access token dan refresh token baru
type TokenPairResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}
