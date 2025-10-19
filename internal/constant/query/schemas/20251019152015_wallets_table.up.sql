CREATE TABLE wallets (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	merchant_id UUID NOT NULL,
	name VARCHAR NOT NULL,
	description VARCHAR NULL,
	type wallet_type NOT NULL,
	wallet_id VARCHAR NOT NULL,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT wallet_merchant_id_constraint FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX wallet_id_idx ON wallets (wallet_id) WHERE deleted_at IS NULL;
