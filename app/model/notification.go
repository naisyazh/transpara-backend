package model

import "time"

// Notification menyimpan notifikasi untuk setiap pengguna.
type Notification struct {
	ID               uint64    `json:"id"`
	UserID           uint64    `json:"user_id"`
	Title            string    `json:"title"`
	Message          string    `json:"message"`
	NotificationType string    `json:"notification_type"`
	RelatedID        *uint64   `json:"related_id"`
	IsRead           bool      `json:"is_read"`
	CreatedAt        time.Time `json:"created_at"`
}

// NotificationRepository adalah kontrak akses data notifikasi.
type NotificationRepository interface {
	Create(notification *Notification) error
	FindByUserID(userID uint64) ([]Notification, error)
	CountUnread(userID uint64) (int, error)
	MarkAsRead(id, userID uint64) error
	MarkAllAsRead(userID uint64) error
}
