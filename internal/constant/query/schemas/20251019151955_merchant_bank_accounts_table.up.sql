CREATE TABLE public.merchant_bank_accounts (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	merchant_id UUID NOT NULL,
	account_number TEXT NOT NULL,
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	bank_id UUID NOT NULL,
	default_account public.status_bool NOT NULL DEFAULT 'NO'::public.status_bool,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT merchant_bank_accounts_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES public.merchants(id) NOT VALID
);