CREATE TYPE qr_codes_type AS ENUM ('DYNAMIC', 'STATIC');

CREATE TABLE qr_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id UUID NOT NULL,
    amount DECIMAL,
    type qr_codes_type NOT NULL DEFAULT 'DYNAMIC',
    status status NOT NULL DEFAULT 'ACTIVE',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT check_object_id CHECK ((type ='DYNAMIC' AND amount is null) OR (type ='STATIC' AND amount is not null))
);

ALTER TABLE qr_codes ADD CONSTRAINT qr_codes_wallet_id_constraint FOREIGN KEY (wallet_id) REFERENCES wallets (id) ON DELETE CASCADE;
