package notification

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hibiken/asynq"
)

const TypeEmailNotification = "notification:email"

// EmailPayload adalah data email yang akan dimasukkan ke antrean.
type EmailPayload struct {
	To       string `json:"to"`
	Subject  string `json:"subject"`
	HTMLBody string `json:"html_body"`
}

// NewEmailTask membuat task email baru.
func NewEmailTask(to, subject, htmlBody string) (*asynq.Task, error) {
	if to == "" {
		return nil, errors.New("alamat email penerima tidak boleh kosong")
	}

	if subject == "" {
		return nil, errors.New("subject email tidak boleh kosong")
	}

	if htmlBody == "" {
		return nil, errors.New("isi email tidak boleh kosong")
	}

	payload, err := json.Marshal(EmailPayload{
		To:       to,
		Subject:  subject,
		HTMLBody: htmlBody,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal membuat payload email: %w", err)
	}

	return asynq.NewTask(TypeEmailNotification, payload), nil
}

// EnqueueEmail memasukkan email ke antrean Redis.
func EnqueueEmail(
	client *asynq.Client,
	to, subject, htmlBody string,
) (*asynq.TaskInfo, error) {
	if client == nil {
		return nil, errors.New("asynq client belum tersedia")
	}

	task, err := NewEmailTask(to, subject, htmlBody)
	if err != nil {
		return nil, err
	}

	info, err := client.Enqueue(
		task,
		asynq.MaxRetry(5),
	)

	if err != nil {
		return nil, fmt.Errorf("gagal memasukkan email ke antrean: %w", err)
	}

	return info, nil
}
