-- 1. Drop CHECK constraint for payment target (user_id OR merchant_id)
ALTER TABLE payment_intents 
DROP CONSTRAINT IF EXISTS chk_payment_target;

-- 2. Add NOT NULL back to merchant_id (if needed by your original schema)
ALTER TABLE payment_intents 
ALTER COLUMN merchant_id SET NOT NULL;

-- 3. Drop foreign key constraint on user_id (which references users.sso_id)
ALTER TABLE payment_intents 
DROP CONSTRAINT IF EXISTS fk_payment_intents_user_id;

-- 4. Drop column: user_id
ALTER TABLE payment_intents 
DROP COLUMN IF EXISTS user_id;

-- 5. Drop column: payment_reason
ALTER TABLE payment_intents 
DROP COLUMN IF EXISTS payment_reason;

-- 6. Drop ENUM type: payment_reason
DROP TYPE IF EXISTS payment_reason;