CREATE TABLE payment_links (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	merchant_id UUID NOT NULL,
	wallet_id UUID NULL,
	title TEXT NOT NULL,
	link_url TEXT NOT NULL,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	expires_at TIMESTAMP NULL,
	description TEXT NULL,
	currency_id UUID NOT NULL,
	customer_phone TEXT NULL,
	customer_name TEXT NULL,
	customer_email TEXT NULL,
	payment_method_list UUID[] NULL,
	is_product_based status_bool NOT NULL DEFAULT 'NO'::status_bool,
	created_at TIMESTAMP NULL DEFAULT now()::TIMESTAMP,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	total_amount DECIMAL NULL,
	max_usage BIGINT NULL,
	code VARCHAR NOT NULL,
	CONSTRAINT payment_links_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE,
	CONSTRAINT payment_links_currency_id_fkey FOREIGN KEY (currency_id) REFERENCES currencies(id) ON DELETE CASCADE,
	CONSTRAINT payment_links_wallet_id_fkey FOREIGN KEY (wallet_id) REFERENCES wallets(id) ON DELETE SET NULL
);

CREATE UNIQUE INDEX payment_links_code_key ON payment_links (code);
CREATE INDEX idx_payment_links_wallet_id ON payment_links (wallet_id);
CREATE INDEX idx_payment_links_merchant_id ON payment_links (merchant_id);
CREATE INDEX idx_payment_links_short_code ON payment_links (code);
CREATE INDEX idx_payment_links_status ON payment_links (status);
CREATE INDEX idx_payment_links_expires_at ON payment_links (expires_at);
CREATE INDEX idx_payment_links_created_at ON payment_links (created_at);
