-- Step 1: Add wallet_id column
ALTER TABLE users
ADD COLUMN wallet_id VARCHAR(255);
CREATE INDEX idx_users_wallet_id ON users(wallet_id);

-- Step 2: Add pg_receivable_wallet_id column
ALTER TABLE users
ADD COLUMN pg_receivable_wallet_id VARCHAR(255);
CREATE INDEX idx_users_pg_wallet_id ON users(pg_receivable_wallet_id);
