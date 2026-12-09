
-- Migration: 004_create_budgets_table.sql
-- Database: PostgreSQL
-- Membuat tabel budgets

CREATE TABLE IF NOT EXISTS budgets (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(150) NOT NULL,
    description TEXT,
    max_amount  DECIMAL(15,2) NOT NULL,
    start_date  DATE NOT NULL,
    end_date    DATE NOT NULL,
    created_by  BIGINT NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_budgets_user
        FOREIGN KEY (created_by)
        REFERENCES users (id),

    CONSTRAINT chk_budgets_amount
        CHECK (max_amount > 0),

    CONSTRAINT chk_budgets_period
        CHECK (end_date >= start_date)
);

CREATE INDEX IF NOT EXISTS idx_budgets_created_by
ON budgets (created_by);

COMMENT ON COLUMN budgets.name
IS 'Nama pos anggaran atau kegiatan';

COMMENT ON COLUMN budgets.description
IS 'Keterangan tambahan (opsional)';

COMMENT ON COLUMN budgets.max_amount
IS 'Batas maksimal dana untuk pos ini';

COMMENT ON COLUMN budgets.created_by
IS 'ID bendahara pembuat pos';