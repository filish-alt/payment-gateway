CREATE TABLE public.merchant_keys (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	token_id UUID NOT NULL,
	webhook_secret TEXT NOT NULL,
	merchant_id UUID NOT NULL,
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT merchant_keys_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES public.merchants(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX un_webhook_secret ON public.merchant_keys (webhook_secret);
CREATE UNIQUE INDEX un_token_id ON public.merchant_keys (token_id);
CREATE UNIQUE INDEX merchant_key_unique_active_status ON public.merchant_keys (merchant_id) WHERE status = 'ACTIVE'::public.status;
