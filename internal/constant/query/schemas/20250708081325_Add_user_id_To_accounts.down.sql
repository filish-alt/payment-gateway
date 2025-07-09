-- Step 1: Drop the CHECK constraint
ALTER TABLE accounts
DROP CONSTRAINT account_user_or_merchant_not_null;

-- Step 2: Drop the user_id column
ALTER TABLE accounts
DROP COLUMN user_id;

-- Step 3: Make merchant_id NOT NULL again
ALTER TABLE accounts
ALTER COLUMN merchant_id SET NOT NULL;
-- Step 4: Drop the wallet_id column
ALTER TABLE users
DROP COLUMN wallet_id;