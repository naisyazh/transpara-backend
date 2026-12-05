-- Migration 012: Buat tabel token_blacklist untuk fitur logout
-- Token yang sudah di-logout disimpan di sini agar tidak bisa dipakai lagi

CREATE TABLE IF NOT EXISTS token_blacklist (
    id          BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT,
    token       TEXT             NOT NULL,
    expired_at  DATETIME         NOT NULL,
    created_at  DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    INDEX idx_token_blacklist_expired (expired_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
