
-- Migration: 007_add_role_to_users.sql
-- Database: PostgreSQL

ALTER TABLE users
ADD COLUMN IF NOT EXISTS role VARCHAR(20) NOT NULL DEFAULT 'anggota';

ALTER TABLE users
ADD CONSTRAINT chk_users_role
CHECK (role IN ('anggota', 'bendahara'));
