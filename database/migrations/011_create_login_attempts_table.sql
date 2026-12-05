-- Migration 011: Buat tabel login_attempts untuk rate limiting login
-- Mencatat percobaan login gagal per email untuk mencegah brute force

CREATE TABLE IF NOT EXISTS login_attempts (
    id          BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT,
    email       VARCHAR(255)     NOT NULL,
    attempts    INT              NOT NULL DEFAULT 1,
    blocked_until DATETIME       NULL DEFAULT NULL,
    last_attempt_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at  DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_login_attempts_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
