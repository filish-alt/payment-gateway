ALTER TABLE call_backs ADD COLUMN merchant_id UUID NOT NULL;
ALTER TABLE call_backs ADD COLUMN transaction_id UUID NULL;
ALTER TABLE call_backs ADD COLUMN payment_type payment_type NOT NULL;
ALTER TABLE call_backs ADD COLUMN payment_provider VARCHAR NULL;
ALTER TABLE call_backs ADD COLUMN method methods NOT NULL DEFAULT 'POST';
ALTER TABLE call_backs ADD COLUMN last_response_code INT8 NULL;
ALTER TABLE call_backs ADD COLUMN next_retry_at TIMESTAMPTZ NULL;

CREATE INDEX idx_call_backs_merchant_id ON call_backs(merchant_id);

ALTER TABLE call_backs 
ADD CONSTRAINT call_backs_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;
ALTER TABLE call_backs
ADD CONSTRAINT call_backs_transaction_id_fkey
FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE CASCADE;
