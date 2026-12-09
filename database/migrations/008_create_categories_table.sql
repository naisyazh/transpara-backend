
-- Migration: 008_create_categories_table.sql
-- Database: PostgreSQL

CREATE TABLE IF NOT EXISTS categories (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    type       VARCHAR(10) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uq_category_name_type UNIQUE (name, type),
    CONSTRAINT chk_category_type
        CHECK (type IN ('income', 'expense'))
);

INSERT INTO categories (name, type) VALUES
    ('Iuran Anggota', 'income'),
    ('Donasi',        'income'),
    ('Lain-lain',     'income'),
    ('Konsumsi',      'expense'),
    ('Perlengkapan',  'expense'),
    ('Kegiatan',      'expense'),
    ('Lain-lain',     'expense')
ON CONFLICT (name, type) DO NOTHING;
