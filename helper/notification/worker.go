package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hibiken/asynq"
)

// EmailSender adalah kontrak fungsi pengiriman email.
type EmailSender interface {
	SendNotification(toEmail, subject, htmlBody string) error
}

// EmailHandler menangani task pengiriman email.
type EmailHandler struct {
	emailService EmailSender
}

// NewEmailHandler membuat handler email baru.
func NewEmailHandler(emailService EmailSender) *EmailHandler {
	return &EmailHandler{
		emailService: emailService,
	}
}

// ProcessTask memproses task email dari antrean Redis.
func (h *EmailHandler) ProcessTask(
	ctx context.Context,
	task *asynq.Task,
) error {
	if h.emailService == nil {
		return errors.New("email service belum tersedia")
	}

	var payload EmailPayload

	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return fmt.Errorf("gagal membaca payload email: %w", err)
	}

	if payload.To == "" || payload.Subject == "" || payload.HTMLBody == "" {
		return errors.New("payload email tidak lengkap")
	}

	err = h.emailService.SendNotification(
		payload.To,
		payload.Subject,
		payload.HTMLBody,
	)
	if err != nil {
		return fmt.Errorf("gagal memproses pengiriman email: %w", err)
	}

	return nil
}

// NewEmailWorker membuat Asynq server dan mendaftarkan handler email.
func NewEmailWorker(
	redisOpt asynq.RedisClientOpt,
	emailService EmailSender,
) (*asynq.Server, *asynq.ServeMux) {
	server := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: 10,
		},
	)

	mux := asynq.NewServeMux()
	handler := NewEmailHandler(emailService)

	mux.HandleFunc(
		TypeEmailNotification,
		handler.ProcessTask,
	)

	return server, mux
}
