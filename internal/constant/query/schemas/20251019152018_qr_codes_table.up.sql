CREATE TABLE qr_codes (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	wallet_id UUID NOT NULL,
	amount DECIMAL NULL,
	type qr_codes_type NOT NULL DEFAULT 'DYNAMIC'::qr_codes_type,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	expires_at TIMESTAMPTZ NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	name VARCHAR(255) NULL,
	description TEXT NULL,
	CONSTRAINT qr_codes_wallet_id_constraint FOREIGN KEY (wallet_id) REFERENCES wallets(id) ON DELETE CASCADE NOT VALID,
	CONSTRAINT check_object_id CHECK (((type = 'DYNAMIC'::qr_codes_type) AND (amount IS NULL)) OR ((type = 'STATIC'::qr_codes_type) AND (amount IS NOT NULL)))
);