package model

import "time"

// LoginAttempt mencatat percobaan login gagal per email.
// Digunakan untuk mencegah serangan brute force pada endpoint login.
type LoginAttempt struct {
	ID             uint64     `json:"id"`
	Email          string     `json:"email"`
	Attempts       int        `json:"attempts"`
	BlockedUntil   *time.Time `json:"blocked_until"`
	LastAttemptAt  time.Time  `json:"last_attempt_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

const (
	// LoginMaxAttempt adalah batas maksimal percobaan login gagal sebelum diblokir
	LoginMaxAttempt = 5
	// LoginBlockDuration adalah durasi pemblokiran akun setelah melebihi batas percobaan
	LoginBlockDuration = 15 * time.Minute
)

// LoginAttemptRepository adalah kontrak operasi database untuk LoginAttempt.
type LoginAttemptRepository interface {
	// FindByEmail mencari record login attempt berdasarkan email
	FindByEmail(email string) (*LoginAttempt, error)
	// IncrementAttempt menambah hitungan percobaan gagal
	IncrementAttempt(email string) error
	// BlockEmail memblokir email selama durasi tertentu
	BlockEmail(email string, until time.Time) error
	// ResetAttempt mereset hitungan percobaan setelah login berhasil
	ResetAttempt(email string) error
}
