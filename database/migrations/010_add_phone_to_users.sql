-- Migration 010: Tambah kolom phone ke tabel users
-- Digunakan untuk fitur profil user (opsional, bisa null)

ALTER TABLE users
    ADD COLUMN phone VARCHAR(20) NULL DEFAULT NULL AFTER email;
