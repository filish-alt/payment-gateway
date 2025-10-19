CREATE TABLE public.configs (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	max_payout DECIMAL NOT NULL DEFAULT 10000::DECIMAL,
	min_payout DECIMAL NOT NULL DEFAULT 100::DECIMAL,
	tax DECIMAL NOT NULL DEFAULT 500::DECIMAL,
	vat DECIMAL NOT NULL DEFAULT 200::DECIMAL,
	service_fee DECIMAL NOT NULL DEFAULT 500::DECIMAL,
	version INT NOT NULL DEFAULT nextval('public.configs_version_seq'),
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	created_at TIMESTAMP NOT NULL DEFAULT now()::TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT now()::TIMESTAMP,
	deleted_at TIMESTAMP NULL,
	custom_service_fee DECIMAL NOT NULL DEFAULT 500::DECIMAL
);

CREATE UNIQUE INDEX version ON public.configs (version);
