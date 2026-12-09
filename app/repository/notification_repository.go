package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/transpara/backend/app/model"
)

type notificationRepository struct {
	db *sql.DB
}

// NewNotificationRepository membuat repository notifikasi baru.
func NewNotificationRepository(db *sql.DB) model.NotificationRepository {
	return &notificationRepository{
		db: db,
	}
}

// Create menyimpan notifikasi baru.
func (r *notificationRepository) Create(notification *model.Notification) error {
	query := `
		INSERT INTO notifications (
			user_id,
			title,
			message,
			notification_type,
			related_id,
			is_read
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	result, err := r.db.Exec(
		query,
		notification.UserID,
		notification.Title,
		notification.Message,
		notification.NotificationType,
		notification.RelatedID,
		notification.IsRead,
	)
	if err != nil {
		return fmt.Errorf("gagal menyimpan notifikasi: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("gagal mengambil ID notifikasi: %w", err)
	}

	notification.ID = uint64(id)

	return nil
}

// FindByUserID mengambil semua notifikasi milik pengguna.
func (r *notificationRepository) FindByUserID(userID uint64) ([]model.Notification, error) {
	query := `
		SELECT
			id,
			user_id,
			title,
			message,
			notification_type,
			related_id,
			is_read,
			created_at
		FROM notifications
		WHERE user_id = ?
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil notifikasi: %w", err)
	}
	defer rows.Close()

	notifications := make([]model.Notification, 0)

	for rows.Next() {
		var notification model.Notification

		err := rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.Title,
			&notification.Message,
			&notification.NotificationType,
			&notification.RelatedID,
			&notification.IsRead,
			&notification.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca data notifikasi: %w", err)
		}

		notifications = append(notifications, notification)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca hasil query: %w", err)
	}

	return notifications, nil
}

// CountUnread menghitung notifikasi yang belum dibaca.
func (r *notificationRepository) CountUnread(userID uint64) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM notifications
		WHERE user_id = ? AND is_read = FALSE
	`

	var count int

	err := r.db.QueryRow(query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("gagal menghitung notifikasi: %w", err)
	}

	return count, nil
}

// MarkAsRead menandai satu notifikasi sebagai sudah dibaca.
func (r *notificationRepository) MarkAsRead(id, userID uint64) error {
	query := `
		UPDATE notifications
		SET is_read = TRUE
		WHERE id = ? AND user_id = ?
	`

	result, err := r.db.Exec(query, id, userID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui notifikasi: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		var exists int

		err := r.db.QueryRow(
			`SELECT COUNT(*) FROM notifications WHERE id = ? AND user_id = ?`,
			id,
			userID,
		).Scan(&exists)

		if err != nil {
			return err
		}

		if exists == 0 {
			return errors.New("notifikasi tidak ditemukan")
		}
	}

	return nil
}

// MarkAllAsRead menandai semua notifikasi pengguna sebagai sudah dibaca.
func (r *notificationRepository) MarkAllAsRead(userID uint64) error {
	query := `
		UPDATE notifications
		SET is_read = TRUE
		WHERE user_id = ? AND is_read = FALSE
	`

	_, err := r.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui semua notifikasi: %w", err)
	}

	return nil
}
