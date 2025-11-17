-- ===========================
--  Initial schema migration
-- ===========================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ---------------------------
-- customers
-- ---------------------------
CREATE TABLE customers (
    id              BIGSERIAL PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

-- ---------------------------
-- deposit_types (master data)
-- ---------------------------
CREATE TABLE deposit_types (
    id                      BIGSERIAL PRIMARY KEY,
    name                    VARCHAR(255) NOT NULL,
    annual_interest_rate    NUMERIC(10,4) NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at              TIMESTAMPTZ
);

-- ---------------------------
-- accounts
-- ---------------------------
CREATE TABLE accounts (
    id                      BIGSERIAL PRIMARY KEY,
    customer_id             BIGINT NOT NULL REFERENCES customers(id),
    name                    VARCHAR(255) NOT NULL,

    balance                 NUMERIC(18,2) NOT NULL DEFAULT 0,

    deposit_type_id         BIGINT NOT NULL REFERENCES deposit_types(id),
    deposit_type_name       VARCHAR(255) NOT NULL,
    annual_interest_rate    NUMERIC(10,4) NOT NULL,

    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at              TIMESTAMPTZ
);

CREATE INDEX idx_accounts_customer ON accounts(customer_id);


-- ---------------------------
-- account_transactions
-- ---------------------------
CREATE TYPE transaction_types AS ENUM ('deposit', 'withdrawal', 'interest');

CREATE TABLE account_transactions (
    id              BIGSERIAL PRIMARY KEY,
    account_id      BIGINT NOT NULL REFERENCES accounts(id),
    amount          NUMERIC(18,2) NOT NULL,
    type            transaction_types NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_transactions_account ON account_transactions(account_id);
