CREATE TABLE public.users (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	sso_id TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	wallet_id VARCHAR(255) NULL,
	pg_receivable_wallet_id VARCHAR(255) NULL,
	pin_hash TEXT NULL,
	pin_set_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX users_sso_id_key ON public.users (sso_id);
CREATE INDEX idx_users_wallet_id ON public.users (wallet_id);
CREATE INDEX idx_users_pg_wallet_id ON public.users (pg_receivable_wallet_id);
