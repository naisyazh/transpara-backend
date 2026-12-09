package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/transpara/backend/app/model"
)

type loginAttemptRepository struct {
	db *sql.DB
}

// NewLoginAttemptRepository membuat instance loginAttemptRepository baru.
func NewLoginAttemptRepository(db *sql.DB) model.LoginAttemptRepository {
	return &loginAttemptRepository{db: db}
}

// FindByEmail mencari record login attempt berdasarkan email.
func (r *loginAttemptRepository) FindByEmail(email string) (*model.LoginAttempt, error) {
	query := `
		SELECT id, email, attempts, blocked_until, last_attempt_at, created_at
		FROM login_attempts
		WHERE email = $1
		LIMIT 1`

	la := &model.LoginAttempt{}

	err := r.db.QueryRow(query, email).Scan(
		&la.ID,
		&la.Email,
		&la.Attempts,
		&la.BlockedUntil,
		&la.LastAttemptAt,
		&la.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("record tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mencari login attempt: %w", err)
	}

	return la, nil
}

// IncrementAttempt menambah hitungan percobaan login gagal.
func (r *loginAttemptRepository) IncrementAttempt(email string) error {
	query := `
		INSERT INTO login_attempts (email, attempts, last_attempt_at)
		VALUES ($1, 1, CURRENT_TIMESTAMP)
		ON CONFLICT (email)
		DO UPDATE SET
			attempts = login_attempts.attempts + 1,
			last_attempt_at = CURRENT_TIMESTAMP`

	_, err := r.db.Exec(query, email)
	if err != nil {
		return fmt.Errorf("gagal mencatat login attempt: %w", err)
	}

	return nil
}

// BlockEmail memblokir email login sampai waktu tertentu.
func (r *loginAttemptRepository) BlockEmail(email string, until time.Time) error {
	query := `
		INSERT INTO login_attempts (
			email, attempts, blocked_until, last_attempt_at
		)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP)
		ON CONFLICT (email)
		DO UPDATE SET
			blocked_until = EXCLUDED.blocked_until,
			attempts = EXCLUDED.attempts,
			last_attempt_at = CURRENT_TIMESTAMP`

	_, err := r.db.Exec(query, email, model.LoginMaxAttempt, until)
	if err != nil {
		return fmt.Errorf("gagal memblokir email: %w", err)
	}

	return nil
}

// ResetAttempt mereset hitungan percobaan login.
func (r *loginAttemptRepository) ResetAttempt(email string) error {
	query := `
		UPDATE login_attempts
		SET attempts = 0, blocked_until = NULL
		WHERE email = $1`

	_, err := r.db.Exec(query, email)
	if err != nil {
		return fmt.Errorf("gagal mereset login attempt: %w", err)
	}

	return nil
}
