-- Reverse migration
DROP TABLE IF EXISTS account_transactions;
DROP TYPE IF EXISTS transaction_types;

DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS deposit_types;
DROP TABLE IF EXISTS customers;
