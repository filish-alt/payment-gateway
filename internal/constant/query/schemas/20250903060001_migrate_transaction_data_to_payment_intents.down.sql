-- Revert transaction data migration from payment_intents table
-- This clears the transaction data from payment_intents but does not restore transactions table

-- Clear the transaction fields from payment_intents
UPDATE payment_intents 
SET 
    provider_trans_id = NULL,
    payment_method_id = NULL,
    trans_time = NULL,
    acc_transaction_id = NULL
WHERE provider_trans_id IS NOT NULL 
    OR payment_method_id IS NOT NULL 
    OR trans_time IS NOT NULL 
    OR acc_transaction_id IS NOT NULL;
