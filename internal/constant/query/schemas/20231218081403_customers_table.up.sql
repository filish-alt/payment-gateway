CREATE TABLE customers (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
merchant_id UUID NOT NULL,
full_name STRING NULL,
phone_number STRING NOT NULL,
email STRING NULL,
status status NOT NULL DEFAULT 'ACTIVE',
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX unique_customer_merchant on customers (merchant_id , phone_number ) WHERE deleted_at IS NULL;

ALTER TABLE customers 
ADD CONSTRAINT customers_merchant_id_fkey 
FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE;