-- Drop indexes first
DROP INDEX IF EXISTS idx_users_wallet_id;
DROP INDEX IF EXISTS idx_users_pg_wallet_id;

-- Drop columns
ALTER TABLE users
DROP COLUMN IF EXISTS wallet_id;
ALTER TABLE users
DROP COLUMN IF EXISTS pg_receivable_wallet_id;