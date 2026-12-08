-- Migration 014: Buat tabel password_resets untuk fitur lupa password
-- Menyimpan OTP reset password yang dikirim ke email user

CREATE TABLE IF NOT EXISTS password_resets (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    email      VARCHAR(255)    NOT NULL,
    otp_hash   VARCHAR(255)    NOT NULL,
    expired_at DATETIME        NOT NULL,
    is_used    TINYINT(1)      NOT NULL DEFAULT 0,
    created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    INDEX idx_password_resets_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
