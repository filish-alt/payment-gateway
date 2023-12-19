CREATE TABLE user_mandate (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
payment_method_id UUID NOT NULL,
payer_ref_id UUID NOT NULL DEFAULT gen_random_uuid(),
status subscription_status NOT NULL DEFAULT 'PENDING',
payment_provider_mandate_id STRING NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);
CREATE UNIQUE INDEX user_mandate_payer_ref_id_key on user_mandate (payer_ref_id);

ALTER TABLE user_mandate 
ADD CONSTRAINT user_mandate_payment_method_id_fkey 
FOREIGN KEY (payment_method_id) REFERENCES user_subscription_payment_methods(id) ON DELETE CASCADE;