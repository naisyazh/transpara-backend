
-- Migration: 005_create_expense_requests_table.sql
-- Database: PostgreSQL

CREATE TABLE IF NOT EXISTS expense_requests (
    id           BIGSERIAL PRIMARY KEY,
    budget_id    BIGINT NOT NULL,
    requested_by BIGINT NOT NULL,
    title        VARCHAR(150) NOT NULL,
    amount       DECIMAL(15,2) NOT NULL,
    reason       TEXT NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'pending',
    yes_votes    INTEGER NOT NULL DEFAULT 0,
    no_votes     INTEGER NOT NULL DEFAULT 0,
    decided_at   TIMESTAMP NULL,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_er_budget
        FOREIGN KEY (budget_id)
        REFERENCES budgets (id),

    CONSTRAINT fk_er_user
        FOREIGN KEY (requested_by)
        REFERENCES users (id),

    CONSTRAINT chk_er_amount
        CHECK (amount > 0),

    CONSTRAINT chk_er_status
        CHECK (status IN ('pending', 'approved', 'rejected')),

    CONSTRAINT chk_er_yes_votes
        CHECK (yes_votes >= 0),

    CONSTRAINT chk_er_no_votes
        CHECK (no_votes >= 0)
);

CREATE INDEX IF NOT EXISTS idx_er_budget
ON expense_requests (budget_id);

CREATE INDEX IF NOT EXISTS idx_er_requested_by
ON expense_requests (requested_by);

CREATE INDEX IF NOT EXISTS idx_er_status
ON expense_requests (status);