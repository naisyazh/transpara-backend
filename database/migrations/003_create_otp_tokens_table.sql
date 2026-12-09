
-- Migration: 003_create_otp_tokens_table.sql
-- Database: PostgreSQL
-- Membuat tabel otp_tokens

CREATE TABLE IF NOT EXISTS otp_tokens (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL,
    otp_hash      VARCHAR(255) NOT NULL,
    expires_at    TIMESTAMP NOT NULL,
    is_used       BOOLEAN NOT NULL DEFAULT FALSE,
    attempt_count SMALLINT NOT NULL DEFAULT 0,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_otp_user
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_otp_user_id
ON otp_tokens (user_id);

COMMENT ON COLUMN otp_tokens.otp_hash
IS 'bcrypt hash dari OTP 6 digit';

COMMENT ON COLUMN otp_tokens.expires_at
IS 'Waktu kadaluarsa OTP (5 menit)';

COMMENT ON COLUMN otp_tokens.is_used
IS 'FALSE = belum dipakai, TRUE = sudah dipakai';

COMMENT ON COLUMN otp_tokens.attempt_count
IS 'Jumlah percobaan verifikasi yang salah';