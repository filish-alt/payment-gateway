-- Add unique constraint to prevent duplicate provider transactions
-- Only apply constraint when provider_trans_id is not null to allow multiple null values
CREATE UNIQUE INDEX unique_provider_transaction_payment_intents 
ON payment_intents (provider_trans_id, payment_method_id) 
WHERE provider_trans_id IS NOT NULL AND deleted_at IS NULL;

-- Add index for better query performance on payment_method_id
CREATE INDEX idx_payment_intents_payment_method_id 
ON payment_intents (payment_method_id) 
WHERE payment_method_id IS NOT NULL AND deleted_at IS NULL;