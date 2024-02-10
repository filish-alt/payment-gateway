CREATE TABLE payment_provider_configs (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
merchant_id UUID NOT NULL,
payment_method_id UUID NOT NULL,
config JSON NOT NULL,
status status NOT NULL DEFAULT 'PENDING',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX uniqu_merchant_provider_configs on  payment_provider_configs (merchant_id,payment_method_id) WHERE status='ACTIVE' and deleted_at IS NULL;
ALTER TABLE payment_provider_configs
  ADD CONSTRAINT payment_provider_configs_merchant_id_fkey 
  FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE,
  ADD CONSTRAINT payment_provider_configs_payment_method_id_fkey 
  FOREIGN KEY (payment_method_id) REFERENCES payment_methods(id) ON DELETE CASCADE;