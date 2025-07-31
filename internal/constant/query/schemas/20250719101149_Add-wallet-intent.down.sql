-- 1. Drop foreign key constraints
ALTER TABLE topup_payment_intents
DROP CONSTRAINT IF EXISTS fk_topup_user_id;

ALTER TABLE topup_payment_intents
DROP CONSTRAINT IF EXISTS fk_topup_currency_id;

-- 2. Drop table
DROP TABLE IF EXISTS topup_payment_intents;

-- 3. Drop ENUM types
DROP TYPE IF EXISTS payment_reason;
DROP TYPE IF EXISTS payment_status;
