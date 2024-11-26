CREATE TABLE merchant_payment_keys (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
token_id UUID NOT NULL,
client_id STRING NOT NULL,
merchant_id UUID NOT NULL,
payment_method_id UUID NOT NULL,
status status NOT NULL DEFAULT 'ACTIVE',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE merchant_payment_keys 
ADD CONSTRAINT merchant_payment_keys_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;

ALTER TABLE merchant_payment_keys 
ADD CONSTRAINT merchant_payment_keys_payment_method_id_fkey 
FOREIGN KEY (payment_method_id) REFERENCES payment_methods(id) ON DELETE CASCADE;

CREATE UNIQUE INDEX un_client_id on merchant_payment_keys (client_id);
CREATE UNIQUE INDEX un_token_id on merchant_payment_keys (token_id);
CREATE UNIQUE INDEX merchant_payment_key_unique_active_status on merchant_payment_keys (merchant_id,payment_method_id) WHERE status = 'ACTIVE';