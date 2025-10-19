CREATE TABLE payment_provider_configs (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	merchant_id UUID NOT NULL,
	payment_method_id UUID NOT NULL,
	config JSON NOT NULL,
	status status NOT NULL DEFAULT 'PENDING'::status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT payment_provider_configs_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE,
	CONSTRAINT payment_provider_configs_payment_method_id_fkey FOREIGN KEY (payment_method_id) REFERENCES payment_methods(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX uniqu_merchant_provider_configs ON payment_provider_configs (merchant_id ASC, payment_method_id) WHERE (status = 'ACTIVE'::status) AND (deleted_at IS NULL);
