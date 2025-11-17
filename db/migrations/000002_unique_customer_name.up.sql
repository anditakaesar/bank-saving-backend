CREATE UNIQUE INDEX IF NOT EXISTS unq_customer_name_not_deleted
ON customers (name)
WHERE deleted_at IS NULL;
