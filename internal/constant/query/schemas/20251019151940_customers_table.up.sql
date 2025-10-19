CREATE TABLE customers (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	merchant_id UUID NOT NULL,
	full_name TEXT NULL,
	phone_number TEXT NOT NULL,
	email TEXT NULL,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT customers_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX unique_customer_merchant ON customers (merchant_id ASC, phone_number) WHERE deleted_at IS NULL;
CREATE INDEX idx_customers_merchant_phone ON customers (merchant_id ASC, phone_number);
CREATE INDEX idx_customers_merchant ON customers (merchant_id);
