DROP FUNCTION IF EXISTS expire_payment_requests();

-- Remove foreign key from payment_intents
ALTER TABLE payment_intents DROP CONSTRAINT IF EXISTS fk_payment_intents_payment_request_id;
ALTER TABLE payment_intents DROP COLUMN IF EXISTS payment_request_id;

-- Drop main table
DROP TABLE IF EXISTS payment_requests;

-- Drop enums
DROP TYPE IF EXISTS payment_request_status_enum;