ALTER TABLE transactions
ADD CONSTRAINT unique_transaction
UNIQUE (provider_trans_id, payment_method);