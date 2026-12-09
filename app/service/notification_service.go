package service

import (
	"errors"
	"strings"

	"github.com/transpara/backend/app/model"
)

// NotificationService adalah kontrak use case notifikasi.
type NotificationService interface {
	Create(
		userID uint64,
		title, message, notificationType string,
		relatedID *uint64,
	) error

	GetAll(userID uint64) ([]model.Notification, error)
	GetUnreadCount(userID uint64) (int, error)
	MarkAsRead(id, userID uint64) error
	MarkAllAsRead(userID uint64) error
}

type notificationService struct {
	notificationRepo model.NotificationRepository
}

// NewNotificationService membuat service notifikasi baru.
func NewNotificationService(
	notificationRepo model.NotificationRepository,
) NotificationService {
	return &notificationService{
		notificationRepo: notificationRepo,
	}
}

// Create membuat notifikasi baru untuk pengguna.
func (s *notificationService) Create(
	userID uint64,
	title, message, notificationType string,
	relatedID *uint64,
) error {
	if userID == 0 {
		return errors.New("user ID tidak valid")
	}

	title = strings.TrimSpace(title)
	message = strings.TrimSpace(message)
	notificationType = strings.TrimSpace(notificationType)

	if title == "" {
		return errors.New("judul notifikasi tidak boleh kosong")
	}

	if message == "" {
		return errors.New("pesan notifikasi tidak boleh kosong")
	}

	if notificationType == "" {
		return errors.New("jenis notifikasi tidak boleh kosong")
	}

	notification := &model.Notification{
		UserID:           userID,
		Title:            title,
		Message:          message,
		NotificationType: notificationType,
		RelatedID:        relatedID,
		IsRead:           false,
	}

	return s.notificationRepo.Create(notification)
}

// GetAll mengambil seluruh notifikasi milik pengguna.
func (s *notificationService) GetAll(
	userID uint64,
) ([]model.Notification, error) {
	if userID == 0 {
		return nil, errors.New("user ID tidak valid")
	}

	return s.notificationRepo.FindByUserID(userID)
}

// GetUnreadCount menghitung notifikasi yang belum dibaca.
func (s *notificationService) GetUnreadCount(
	userID uint64,
) (int, error) {
	if userID == 0 {
		return 0, errors.New("user ID tidak valid")
	}

	return s.notificationRepo.CountUnread(userID)
}

// MarkAsRead menandai satu notifikasi sebagai sudah dibaca.
func (s *notificationService) MarkAsRead(
	id, userID uint64,
) error {
	if id == 0 || userID == 0 {
		return errors.New("ID notifikasi atau user ID tidak valid")
	}

	return s.notificationRepo.MarkAsRead(id, userID)
}

// MarkAllAsRead menandai seluruh notifikasi pengguna sebagai sudah dibaca.
func (s *notificationService) MarkAllAsRead(
	userID uint64,
) error {
	if userID == 0 {
		return errors.New("user ID tidak valid")
	}

	return s.notificationRepo.MarkAllAsRead(userID)
}
