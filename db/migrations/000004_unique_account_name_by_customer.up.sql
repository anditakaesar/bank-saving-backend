CREATE UNIQUE INDEX IF NOT EXISTS unq_account_name_by_customer_not_deleted
ON accounts (lower(name), customer_id)
WHERE deleted_at IS NULL;