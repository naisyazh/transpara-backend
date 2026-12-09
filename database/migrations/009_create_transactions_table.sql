
-- Migration: 009_create_transactions_table.sql
-- Database: PostgreSQL

CREATE TABLE IF NOT EXISTS transactions (
    id                 BIGSERIAL PRIMARY KEY,
    category_id        BIGINT NOT NULL,
    created_by         BIGINT NOT NULL,
    expense_request_id BIGINT NULL,
    type               VARCHAR(10) NOT NULL,
    amount             DECIMAL(15,2) NOT NULL,
    description        VARCHAR(255) NOT NULL,
    transaction_date   DATE NOT NULL,
    created_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uq_tx_expense_request
        UNIQUE (expense_request_id),

    CONSTRAINT fk_tx_category
        FOREIGN KEY (category_id)
        REFERENCES categories (id),

    CONSTRAINT fk_tx_user
        FOREIGN KEY (created_by)
        REFERENCES users (id),

    CONSTRAINT fk_tx_expense_request
        FOREIGN KEY (expense_request_id)
        REFERENCES expense_requests (id),

    CONSTRAINT chk_tx_amount
        CHECK (amount > 0),

    CONSTRAINT chk_tx_type
        CHECK (type IN ('income', 'expense')),

    CONSTRAINT chk_tx_type_request
        CHECK (
            (type = 'expense' AND expense_request_id IS NOT NULL)
            OR
            (type = 'income' AND expense_request_id IS NULL)
        )
);

CREATE INDEX IF NOT EXISTS idx_tx_category
ON transactions (category_id);

CREATE INDEX IF NOT EXISTS idx_tx_created_by
ON transactions (created_by);

CREATE INDEX IF NOT EXISTS idx_tx_type_date
ON transactions (type, transaction_date);
