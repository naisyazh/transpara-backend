package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/transpara/backend/app/service"
	"github.com/transpara/backend/helper"
	"github.com/transpara/backend/middleware"
)

// NotificationRoute menangani request HTTP notifikasi.
type NotificationRoute struct {
	notificationService service.NotificationService
}

// NewNotificationRoute membuat route notifikasi baru.
func NewNotificationRoute(
	notificationService service.NotificationService,
) *NotificationRoute {
	return &NotificationRoute{
		notificationService: notificationService,
	}
}

// List godoc
// @Summary Ambil daftar notifikasi
// @Description Mengambil semua notifikasi milik pengguna yang sedang login.
// @Tags Notification
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{} "Daftar notifikasi berhasil diambil"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /notifications [get]
func (h *NotificationRoute) List(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return respondFail(
			c,
			fiber.StatusUnauthorized,
			"Sesi tidak valid, silakan login kembali",
		)
	}

	result, err := h.notificationService.GetAll(userID)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(
		c,
		fiber.StatusOK,
		"Daftar notifikasi berhasil diambil",
		result,
	)
}

// UnreadCount godoc
// @Summary Hitung notifikasi belum dibaca
// @Description Menghitung jumlah notifikasi yang belum dibaca oleh pengguna.
// @Tags Notification
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{} "Jumlah notifikasi berhasil diambil"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /notifications/unread-count [get]
func (h *NotificationRoute) UnreadCount(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return respondFail(
			c,
			fiber.StatusUnauthorized,
			"Sesi tidak valid, silakan login kembali",
		)
	}

	count, err := h.notificationService.GetUnreadCount(userID)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(
		c,
		fiber.StatusOK,
		"Jumlah notifikasi belum dibaca berhasil diambil",
		fiber.Map{
			"unread_count": count,
		},
	)
}

// MarkAsRead godoc
// @Summary Tandai notifikasi sudah dibaca
// @Description Menandai satu notifikasi milik pengguna yang sedang login sebagai sudah dibaca.
// @Tags Notification
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID notifikasi"
// @Success 200 {object} map[string]interface{} "Notifikasi berhasil ditandai dibaca"
// @Failure 400 {object} map[string]interface{} "ID notifikasi tidak valid"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Failure 404 {object} map[string]interface{} "Notifikasi tidak ditemukan"
// @Router /notifications/{id}/read [patch]
func (h *NotificationRoute) MarkAsRead(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return respondFail(
			c,
			fiber.StatusUnauthorized,
			"Sesi tidak valid, silakan login kembali",
		)
	}

	id, ok := parsePathID(c)
	if !ok {
		return respondFail(
			c,
			fiber.StatusBadRequest,
			"ID notifikasi tidak valid",
		)
	}

	err := h.notificationService.MarkAsRead(id, userID)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(
		c,
		fiber.StatusOK,
		"Notifikasi berhasil ditandai sudah dibaca",
		nil,
	)
}

// MarkAllAsRead godoc
// @Summary Tandai semua notifikasi sudah dibaca
// @Description Menandai seluruh notifikasi milik pengguna yang sedang login sebagai sudah dibaca.
// @Tags Notification
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{} "Semua notifikasi berhasil ditandai dibaca"
// @Failure 401 {object} map[string]interface{} "Sesi tidak valid"
// @Router /notifications/read-all [patch]
func (h *NotificationRoute) MarkAllAsRead(c *fiber.Ctx) error {
	userID, ok := getAuthUserID(c)
	if !ok {
		return respondFail(
			c,
			fiber.StatusUnauthorized,
			"Sesi tidak valid, silakan login kembali",
		)
	}

	err := h.notificationService.MarkAllAsRead(userID)
	if err != nil {
		return respondDomainError(c, err)
	}

	return respondOK(
		c,
		fiber.StatusOK,
		"Semua notifikasi berhasil ditandai sudah dibaca",
		nil,
	)
}

// SetupNotificationRoutes mendaftarkan seluruh endpoint notifikasi.
func SetupNotificationRoutes(
	app *fiber.App,
	handler *NotificationRoute,
	jwtHelper *helper.JWTHelper,
) {
	notifications := app.Group(
		"/api/v1/notifications",
		middleware.RequireAuth(jwtHelper),
	)

	notifications.Get("/unread-count", handler.UnreadCount)
	notifications.Get("/", handler.List)
	notifications.Patch("/read-all", handler.MarkAllAsRead)
	notifications.Patch("/:id/read", handler.MarkAsRead)
}
