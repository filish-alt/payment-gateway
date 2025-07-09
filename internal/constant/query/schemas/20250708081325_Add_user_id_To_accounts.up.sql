-- Step 1: Add user_id column
ALTER TABLE accounts
ADD COLUMN user_id TEXT REFERENCES users(sso_id) ON DELETE SET NULL;

-- Step 2: Allow merchant_id to be nullable (so either one is required)
ALTER TABLE accounts
ALTER COLUMN merchant_id DROP NOT NULL;

-- Step 3: Add CHECK constraint to ensure at least one is provided
ALTER TABLE accounts
ADD CONSTRAINT account_user_or_merchant_not_null
CHECK (
  merchant_id IS NOT NULL OR user_id IS NOT NULL
);
-- Step 3: Add wallet_id column
ALTER TABLE users
ADD COLUMN wallet_id VARCHAR NOT NULL;
CREATE INDEX idx_users_wallet_id ON users(wallet_id);