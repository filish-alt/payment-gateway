CREATE TABLE public.qr_codes (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	wallet_id UUID NOT NULL,
	amount DECIMAL NULL,
	type public.qr_codes_type NOT NULL DEFAULT 'DYNAMIC'::public.qr_codes_type,
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	expires_at TIMESTAMPTZ NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	name VARCHAR(255) NULL,
	description TEXT NULL,
	CONSTRAINT qr_codes_wallet_id_constraint FOREIGN KEY (wallet_id) REFERENCES public.wallets(id) ON DELETE CASCADE NOT VALID,
	CONSTRAINT check_object_id CHECK (((type = 'DYNAMIC'::public.qr_codes_type) AND (amount IS NULL)) OR ((type = 'STATIC'::public.qr_codes_type) AND (amount IS NOT NULL)))
);