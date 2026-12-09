
-- Migration 010: Tambah kolom phone ke tabel users
-- Database: PostgreSQL

ALTER TABLE users
ADD COLUMN IF NOT EXISTS phone VARCHAR(20) DEFAULT NULL;
