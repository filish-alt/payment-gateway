CREATE TABLE public.payment_methods (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	label TEXT NOT NULL,
	name TEXT NOT NULL,
	logo TEXT NOT NULL,
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	web_support public.status_bool NOT NULL DEFAULT 'YES'::public.status_bool,
	bill_support public.status_bool NOT NULL DEFAULT 'YES'::public.status_bool,
	recurring_support public.status_bool NOT NULL DEFAULT 'YES'::public.status_bool,
	payout_support public.status_bool NOT NULL DEFAULT 'YES'::public.status_bool,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	require_payment_initiation public.status_bool NOT NULL DEFAULT 'YES'::public.status_bool,
	require_account public.status_bool NOT NULL DEFAULT 'NO'::public.status_bool
);