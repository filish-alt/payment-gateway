CREATE TABLE payouts (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
paid_to UUID NOT NULL,
amount DECIMAL NOT NULL,
status payment_status NOT NULL DEFAULT 'PROCESSING',
transaction_id UUID NULL,
provider_trans_id VARCHAR NULL,
remark VARCHAR NULL,
reason_failed VARCHAR NULL,
call_back_url VARCHAR NOT NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE payouts 
ADD CONSTRAINT payouts_paid_to_fkey 
FOREIGN KEY (paid_to) REFERENCES merchant_bank_accounts(id) ON DELETE CASCADE;