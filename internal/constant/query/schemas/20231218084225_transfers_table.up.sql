CREATE TABLE transfers (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
recipient_name STRING NOT NULL,
recipient_account STRING NOT NULL,
transfer_amount DECIMAL NOT NULL,
payment_reference STRING NOT NULL,
transfer_source transfer_source NOT NULL DEFAULT 'EXTERNAL',
bank_identifier UUID NOT NULL,
extra JSON NULL,
return_url STRING NOT NULL,
merchant_id UUID NOT NULL,
call_back_url STRING NOT NULL,
reason_failed STRING NULL,
transaction_id UUID NULL,
provider_trans_id VARCHAR NULL,
status payment_status NOT NULL DEFAULT 'PENDING',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL,
remark VARCHAR NULL
);

ALTER TABLE transfers 
ADD CONSTRAINT transfers_bank_identifier_fkey 
FOREIGN KEY (bank_identifier) REFERENCES payment_methods(id) ON DELETE CASCADE;
ALTER TABLE transfers 
ADD CONSTRAINT transfers_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;