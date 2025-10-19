CREATE TABLE payment_methods (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	label TEXT NOT NULL,
	name TEXT NOT NULL,
	logo TEXT NOT NULL,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	web_support status_bool NOT NULL DEFAULT 'YES'::status_bool,
	bill_support status_bool NOT NULL DEFAULT 'YES'::status_bool,
	recurring_support status_bool NOT NULL DEFAULT 'YES'::status_bool,
	payout_support status_bool NOT NULL DEFAULT 'YES'::status_bool,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	require_payment_initiation status_bool NOT NULL DEFAULT 'YES'::status_bool,
	require_account status_bool NOT NULL DEFAULT 'NO'::status_bool
);