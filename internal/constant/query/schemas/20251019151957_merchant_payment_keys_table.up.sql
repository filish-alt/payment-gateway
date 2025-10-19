CREATE TABLE public.merchant_payment_keys (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	token_id UUID NOT NULL,
	client_id TEXT NOT NULL,
	merchant_id UUID NOT NULL,
	payment_method_id UUID NOT NULL,
	status public.status NOT NULL DEFAULT 'ACTIVE'::public.status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT merchant_payment_keys_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES public.merchants(id) ON DELETE CASCADE,
	CONSTRAINT merchant_payment_keys_payment_method_id_fkey FOREIGN KEY (payment_method_id) REFERENCES public.payment_methods(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX un_client_id ON public.merchant_payment_keys (client_id);
CREATE UNIQUE INDEX un_token_id ON public.merchant_payment_keys (token_id);
CREATE UNIQUE INDEX merchant_payment_key_unique_active_status ON public.merchant_payment_keys (merchant_id ASC, payment_method_id) WHERE status = 'ACTIVE'::public.status;
