-- Add transaction-specific fields to payment_intents table
-- This is part of consolidating transactions table into payment_intents

ALTER TABLE payment_intents 
ADD COLUMN provider_trans_id STRING NULL,
ADD COLUMN payment_method_id UUID NULL,
ADD COLUMN trans_time STRING NULL,
ADD COLUMN acc_transaction_id UUID NULL;
ALTER TABLE call_backs DROP COLUMN transaction_id;

-- Add foreign key constraint for payment_method_id
ALTER TABLE payment_intents 
ADD CONSTRAINT payment_intents_payment_method_id_fkey 
FOREIGN KEY (payment_method_id) REFERENCES payment_methods(id) ON DELETE CASCADE;

-- Add unique constraint to prevent duplicate provider transactions
-- Only apply constraint when provider_trans_id is not null to allow multiple null values
CREATE UNIQUE INDEX unique_provider_transaction_payment_intents 
ON payment_intents (provider_trans_id, payment_method_id) 
WHERE provider_trans_id IS NOT NULL AND deleted_at IS NULL;

-- Add index for better query performance on payment_method_id
CREATE INDEX idx_payment_intents_payment_method_id 
ON payment_intents (payment_method_id) 
WHERE payment_method_id IS NOT NULL AND deleted_at IS NULL;
