CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS balances (
    id      UUID   PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id BIGINT NOT NULL,
    value   BIGINT NOT NULL DEFAULT 0,
    CONSTRAINT uni_balances_user_id UNIQUE (user_id)
);

CREATE TABLE IF NOT EXISTS transactions (
    id         UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    tx_id      TEXT        NOT NULL,
    user_id    BIGINT      NOT NULL,
    amount     TEXT        NOT NULL,
    state      TEXT        NOT NULL,
    type       TEXT        NOT NULL,
    status     TEXT        NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uni_transactions_tx_id UNIQUE (tx_id)
);

-- predefined users with balance 10.00 (stored as cents)
INSERT INTO balances (user_id, value)
VALUES (1, 1000), (2, 1000), (3, 1000)
ON CONFLICT (user_id) DO NOTHING;