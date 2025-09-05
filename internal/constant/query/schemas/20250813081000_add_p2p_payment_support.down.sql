-- Drop indexes
DROP INDEX IF EXISTS idx_payment_intents_bill_share_id;
DROP INDEX IF EXISTS idx_payment_intents_participant_user_id;
DROP INDEX IF EXISTS idx_payment_intents_payer_user_id;

-- Drop check constraint
ALTER TABLE payment_intents DROP CONSTRAINT IF EXISTS chk_payment_type_fields;

ALTER TABLE payment_intents DROP CONSTRAINT IF EXISTS chk_payment_request;

-- Drop foreign key constraints
ALTER TABLE payment_intents DROP CONSTRAINT IF EXISTS fk_payment_intents_participant_id;
ALTER TABLE payment_intents DROP CONSTRAINT IF EXISTS fk_payment_intents_bill_share_id;
ALTER TABLE payment_intents DROP CONSTRAINT IF EXISTS fk_payment_intents_participant_user_id;
ALTER TABLE payment_intents DROP CONSTRAINT IF EXISTS fk_payment_intents_payer_user_id;

-- Drop P2P columns
ALTER TABLE payment_intents DROP COLUMN IF EXISTS participant_id;
ALTER TABLE payment_intents DROP COLUMN IF EXISTS bill_share_id;
ALTER TABLE payment_intents DROP COLUMN IF EXISTS participant_phone;
ALTER TABLE payment_intents DROP COLUMN IF EXISTS participant_user_id;
ALTER TABLE payment_intents DROP COLUMN IF EXISTS payer_user_id;

-- Make merchant_id and customer_id NOT NULL again
-- Note: This will fail if there are P2P records in the table
ALTER TABLE payment_intents ALTER COLUMN customer_id SET NOT NULL;
ALTER TABLE payment_intents ALTER COLUMN merchant_id SET NOT NULL;
ALTER TABLE payment_intents ALTER COLUMN callback_url SET NOT NULL;
ALTER TABLE payment_intents ALTER COLUMN return_url SET NOT NULL;

-- Remove P2P from payment_type enum
-- Note: This is complex in PostgreSQL and requires recreating the enum
