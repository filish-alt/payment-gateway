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


