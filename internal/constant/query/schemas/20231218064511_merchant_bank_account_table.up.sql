CREATE TABLE merchant_bank_accounts (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
merchant_id UUID NOT NULL,
account_number STRING NOT NULL,
status status NOT NULL DEFAULT 'ACTIVE',
bank_id UUID NOT NULL,
default_account status_bool NOT NULL DEFAULT 'NO',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE merchant_bank_accounts 
ADD CONSTRAINT merchant_bank_accounts_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id);