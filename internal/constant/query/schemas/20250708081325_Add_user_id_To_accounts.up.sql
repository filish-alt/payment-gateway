-- Step 3: Add wallet_id column
ALTER TABLE users
ADD COLUMN wallet_id VARCHAR;
CREATE INDEX idx_users_wallet_id ON users(wallet_id);