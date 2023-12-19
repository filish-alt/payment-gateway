CREATE TABLE merchant_keys (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
token_id UUID NOT NULL,
webhook_secret STRING NOT NULL,
merchant_id UUID NOT NULL,
status status NOT NULL DEFAULT 'ACTIVE',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE merchant_keys 
ADD CONSTRAINT merchant_keys_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;

CREATE UNIQUE INDEX un_webhook_secret on merchant_keys (webhook_secret);
CREATE UNIQUE INDEX un_token_id on merchant_keys (token_id);
CREATE UNIQUE INDEX merchant_key_unique_active_status on merchant_keys (merchant_id) WHERE status = 'ACTIVE';
