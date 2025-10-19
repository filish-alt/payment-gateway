CREATE TABLE public.merchants (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name TEXT NOT NULL,
	email TEXT NOT NULL,
	phone_number TEXT NOT NULL,
	address TEXT NOT NULL,
	merchant_name TEXT NULL,
	license_document TEXT NULL,
	license_number TEXT NULL,
	tin_number TEXT NOT NULL,
	secret TEXT NULL,
	logo TEXT NULL,
	recurring TEXT NULL,
	detail TEXT NULL,
	return_url TEXT NULL,
	callback_url TEXT NULL,
	status public.status NOT NULL DEFAULT 'PENDING'::public.status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	service_fee DECIMAL NULL,
	payment_method_list UUID[] NULL,
	merchant_code VARCHAR(255) NULL
);

CREATE UNIQUE INDEX unique_tin_number_not_deleted ON public.merchants (tin_number) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX merchants_merchant_code_key ON public.merchants (merchant_code) WHERE deleted_at IS NULL;
