CREATE TABLE prices (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name TEXT NOT NULL,
	product_id UUID NOT NULL,
	currency_id UUID NOT NULL,
	description TEXT NULL,
	amount DECIMAL NOT NULL,
	expiration TIMESTAMPTZ NULL,
	frequency frequency NOT NULL DEFAULT 'MONTH'::frequency,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	recurring_cycle BIGINT NOT NULL,
	frequency_interval BIGINT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	immediate_cancel_require status_bool NOT NULL DEFAULT 'NO'::status_bool,
	grace_period INTERVAL NOT NULL DEFAULT '02:00:00'::INTERVAL,
	extra JSON NULL,
	surcharge_merchant status_bool NULL DEFAULT 'YES'::status_bool,
	service_id VARCHAR(255) NULL,
	CONSTRAINT prices_currency_id_fkey FOREIGN KEY (currency_id) REFERENCES currencies(id) ON DELETE CASCADE,
	CONSTRAINT prices_product_id_fkey FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
);

CREATE INDEX idx_prices_product ON prices (product_id);
CREATE INDEX prices_currency_id_idx ON prices (currency_id);
