package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/transpara/backend/app/model"
)

type userRepository struct {
	db *sql.DB
}

// NewUserRepository membuat instance userRepository baru.
func NewUserRepository(db *sql.DB) model.UserRepository {
	return &userRepository{db: db}
}

// Save menyimpan user baru ke tabel users.
func (r *userRepository) Save(user *model.User) (*model.User, error) {
	query := `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id`

	var newID uint64

	err := r.db.QueryRow(
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
	).Scan(&newID)

	if err != nil {
		if isDuplicateEmailError(err) {
			return nil, errors.New("email sudah terdaftar, gunakan email lain")
		}
		return nil, fmt.Errorf("gagal menyimpan user: %w", err)
	}

	return r.FindByID(newID)
}

// FindByEmail mencari user berdasarkan alamat email.
func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	query := `
		SELECT id, name, email, COALESCE(phone, ''),
		       password_hash, is_verified, created_at, updated_at
		FROM users
		WHERE email = $1
		LIMIT 1`

	user := &model.User{}

	err := r.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.IsVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mencari user: %w", err)
	}

	return user, nil
}

// FindByID mencari user berdasarkan ID.
func (r *userRepository) FindByID(id uint64) (*model.User, error) {
	query := `
		SELECT id, name, email, COALESCE(phone, ''),
		       password_hash, is_verified, created_at, updated_at
		FROM users
		WHERE id = $1
		LIMIT 1`

	user := &model.User{}

	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.IsVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mencari user: %w", err)
	}

	return user, nil
}

// UpdateVerified menandai akun user sebagai sudah terverifikasi.
func (r *userRepository) UpdateVerified(userID uint64) error {
	query := `UPDATE users SET is_verified = TRUE WHERE id = $1`

	_, err := r.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui status verifikasi: %w", err)
	}

	return nil
}

// UpdateProfile memperbarui nama dan nomor telepon user.
func (r *userRepository) UpdateProfile(userID uint64, name, phone string) error {
	query := `UPDATE users SET name = $1, phone = $2 WHERE id = $3`

	_, err := r.db.Exec(query, name, phone, userID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui profil: %w", err)
	}

	return nil
}

// UpdatePassword memperbarui password hash user.
func (r *userRepository) UpdatePassword(userID uint64, passwordHash string) error {
	query := `UPDATE users SET password_hash = $1 WHERE id = $2`

	_, err := r.db.Exec(query, passwordHash, userID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui password: %w", err)
	}

	return nil
}

// FindVerifiedUsers mengambil seluruh anggota yang sudah terverifikasi.
func (r *userRepository) FindVerifiedUsers() ([]model.User, error) {
	query := `
		SELECT id, name, email, COALESCE(phone, ''),
		       password_hash, is_verified, created_at, updated_at
		FROM users
		WHERE is_verified = TRUE
		ORDER BY id ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil anggota terverifikasi: %w", err)
	}
	defer rows.Close()

	users := make([]model.User, 0)

	for rows.Next() {
		user := model.User{}

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Phone,
			&user.PasswordHash,
			&user.IsVerified,
			&user.CreatedAt,
			&user.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("gagal membaca data anggota: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca daftar anggota: %w", err)
	}

	return users, nil
}

// isDuplicateEmailError memeriksa error UNIQUE constraint PostgreSQL.
func isDuplicateEmailError(err error) bool {
	var pqErr *pq.Error

	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}

	return false
}
