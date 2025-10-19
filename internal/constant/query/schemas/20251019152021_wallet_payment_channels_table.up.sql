CREATE TABLE wallet_payment_channels (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	wallet_id UUID NOT NULL,
	payment_channel_id UUID NOT NULL,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT wallet_payment_channels_payment_channel_constraint FOREIGN KEY (payment_channel_id) REFERENCES payment_methods(id) ON DELETE CASCADE,
	CONSTRAINT wallet_payment_channels_wallet_id_constraint FOREIGN KEY (wallet_id) REFERENCES wallets(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX wallet_id_payment_id_idx ON wallet_payment_channels (wallet_id ASC, payment_channel_id) WHERE deleted_at IS NULL;
