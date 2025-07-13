-- Step 3: Add wallet_id column
ALTER TABLE users
ADD COLUMN wallet_id VARCHAR;
CREATE INDEX idx_users_wallet_id ON users(wallet_id);
-- Step 4: Add foreign key constraint
ALTER TABLE users
ADD COLUMN PG_Receivable_wallet_id VARCHAR;
CREATE INDEX idx_users_pg_wallet_id ON users(PG_Receivable_wallet_id);