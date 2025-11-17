CREATE UNIQUE INDEX IF NOT EXISTS unq_deposit_type_name_not_deleted
ON deposit_types (name)
WHERE deleted_at IS NULL;