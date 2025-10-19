CREATE TABLE discount_codes (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	code VARCHAR(255) NULL,
	merchant_id UUID NOT NULL,
	status status NOT NULL DEFAULT 'PENDING'::status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	is_automatic status_bool NOT NULL DEFAULT 'NO'::status_bool,
	CONSTRAINT discount_codes_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE,
	CONSTRAINT check_merchant_automatic_discount CHECK (((is_automatic = 'YES'::status_bool) AND (code IS NULL)) OR ((is_automatic = 'NO'::status_bool) AND (code IS NOT NULL)))
);

CREATE UNIQUE INDEX uniqu_merchant_discount ON discount_codes (code ASC, merchant_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX unique_merchant_automatic_discount ON discount_codes (is_automatic ASC, merchant_id) WHERE (is_automatic = 'YES'::status_bool) AND (deleted_at IS NULL);
