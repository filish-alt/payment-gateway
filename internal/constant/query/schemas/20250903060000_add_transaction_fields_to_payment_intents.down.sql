ALTER TABLE call_backs ADD COLUMN transaction_id UUID NULL;

-- Drop foreign key constraint
ALTER TABLE payment_intents 
DROP CONSTRAINT IF EXISTS payment_intents_payment_method_id_fkey;

-- Remove the added columns
ALTER TABLE payment_intents 
DROP COLUMN IF EXISTS acc_transaction_id,
DROP COLUMN IF EXISTS trans_time,
DROP COLUMN IF EXISTS payment_method_id,
DROP COLUMN IF EXISTS provider_trans_id;
