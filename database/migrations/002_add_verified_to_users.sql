
-- Migration: 002_add_verified_to_users.sql
-- Database: PostgreSQL
-- Menambahkan kolom verifikasi OTP ke tabel users

ALTER TABLE users
ADD COLUMN IF NOT EXISTS is_verified BOOLEAN NOT NULL DEFAULT FALSE;