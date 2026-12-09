
-- Migration 011: Buat tabel login_attempts
-- Database: PostgreSQL

CREATE TABLE IF NOT EXISTS login_attempts (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 1,
    blocked_until TIMESTAMP NULL DEFAULT NULL,
    last_attempt_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uq_login_attempts_email UNIQUE (email)
);
