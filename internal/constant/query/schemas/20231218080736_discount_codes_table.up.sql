CREATE TABLE discount_codes (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
code VARCHAR(255) NOT NULL,
merchant_id UUID NOT NULL,
status status NOT NULL DEFAULT 'PENDING',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX uniqu_merchant_discount on  discount_codes (code, merchant_id) WHERE deleted_at IS NULL;
ALTER TABLE discount_codes 
ADD CONSTRAINT discount_codes_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;