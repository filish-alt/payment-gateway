-- 1. Create clean ENUM type for payment reason
CREATE TYPE payment_reason AS ENUM (
    'WALLET_TOPUP',
    'MERCHANT_PAYMENT',
    'P2P_TRANSFER',
    'SUBSCRIPTION',
    'REFUND',
    'BONUS'
);

-- 2. Add user_id column (this will store sso_id but named user_id)
ALTER TABLE payment_intents 
ADD COLUMN user_id STRING;

-- 3. Add payment_reason column using the ENUM type
ALTER TABLE payment_intents 
ADD COLUMN payment_reason payment_reason NOT NULL DEFAULT 'MERCHANT_PAYMENT';

-- 4. Add foreign key constraint: payment_intents.user_id → users.sso_id
ALTER TABLE payment_intents 
ADD CONSTRAINT fk_payment_intents_user_id 
FOREIGN KEY (user_id) REFERENCES users(sso_id) ON DELETE CASCADE;

-- 5. Make merchant_id optional
ALTER TABLE payment_intents 
ALTER COLUMN merchant_id DROP NOT NULL;

-- 6. Enforce CHECK constraint: At least one of merchant_id or user_id must be present
ALTER TABLE payment_intents 
ADD CONSTRAINT chk_payment_target 
CHECK (
    merchant_id IS NOT NULL OR user_id IS NOT NULL
);