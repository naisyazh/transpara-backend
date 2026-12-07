package main

import (
	"log"

	"github.com/hibiken/asynq"
	"github.com/transpara/backend/config"
	"github.com/transpara/backend/helper/email"
	"github.com/transpara/backend/helper/notification"
)

func main() {
	// Memuat konfigurasi aplikasi.
	cfg := config.Load()

	// Membuat koneksi Redis.
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}

	// Membuat email service untuk pengiriman melalui SMTP.
	emailService := email.NewEmailService(cfg)

	// Membuat Asynq worker dan handler email.
	server, mux := notification.NewEmailWorker(
		redisOpt,
		emailService,
	)

	log.Println("[WORKER] Memulai email notification worker...")
	log.Printf("[WORKER] Redis terhubung ke %s", cfg.RedisAddr)

	// Menjalankan worker.
	if err := server.Run(mux); err != nil {
		log.Fatalf("[WORKER] Gagal menjalankan worker: %v", err)
	}
}