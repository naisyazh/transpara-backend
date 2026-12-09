
-- Migration: 006_create_expense_votes_table.sql
-- Database: PostgreSQL

CREATE TABLE IF NOT EXISTS expense_votes (
    id                 BIGSERIAL PRIMARY KEY,
    expense_request_id BIGINT NOT NULL,
    user_id            BIGINT NOT NULL,
    vote               VARCHAR(3) NOT NULL,
    created_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uq_vote_once
        UNIQUE (expense_request_id, user_id),

    CONSTRAINT fk_ev_request
        FOREIGN KEY (expense_request_id)
        REFERENCES expense_requests (id)
        ON DELETE CASCADE,

    CONSTRAINT fk_ev_user
        FOREIGN KEY (user_id)
        REFERENCES users (id),

    CONSTRAINT chk_ev_vote
        CHECK (vote IN ('yes', 'no'))
);

CREATE INDEX IF NOT EXISTS idx_ev_user_id
ON expense_votes (user_id);
