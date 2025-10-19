CREATE TABLE public.branches (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	merchant_id UUID NOT NULL,
	merchant_branch_code TEXT NOT NULL,
	name TEXT NULL,
	phone TEXT NULL,
	address TEXT NULL,
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	email TEXT NULL,
	website TEXT NULL,
	is_default public.status_bool NOT NULL DEFAULT 'NO'::public.status_bool,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT branches_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES public.merchants(id) ON DELETE CASCADE NOT VALID
);