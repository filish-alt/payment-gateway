create table wallet_payment_channels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    wallet_id uuid not null,
    payment_channel_id uuid not null,
    status status NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL
);

ALTER TABLE wallet_payment_channels ADD CONSTRAINT wallet_payment_channels_payment_channel_constraint FOREIGN KEY (payment_channel_id) REFERENCES payment_methods (id) ON DELETE CASCADE;
ALTER TABLE wallet_payment_channels ADD CONSTRAINT wallet_payment_channels_wallet_id_constraint FOREIGN KEY (wallet_id) REFERENCES wallets (id) ON DELETE CASCADE;
CREATE UNIQUE INDEX wallet_id_payment_id_idx ON wallet_payment_channels (wallet_id,payment_channel_id) WHERE deleted_at IS NULL;