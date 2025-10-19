CREATE TABLE public.call_backs (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	trials BIGINT NOT NULL,
	status public.call_back_statuses NOT NULL DEFAULT 'PROCESSING'::public.call_back_statuses,
	url TEXT NULL,
	call_back_action TEXT NULL,
	payment_intent_id UUID NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	source TEXT NULL,
	user_subscription_id UUID NULL,
	reason_failed VARCHAR NULL,
	locked public.status_bool NOT NULL DEFAULT 'YES'::public.status_bool,
	merchant_id UUID NOT NULL,
	payment_type public.payment_type NOT NULL,
	payment_provider VARCHAR NULL,
	method public.methods NOT NULL,
	last_response_code BIGINT NULL,
	next_retry_at TIMESTAMPTZ NULL,
	trigger_count BIGINT NOT NULL DEFAULT 0::INT8,
	CONSTRAINT call_backs_payment_intent_id_fkey FOREIGN KEY (payment_intent_id) REFERENCES public.payment_intents(id) ON DELETE CASCADE,
	CONSTRAINT call_backs_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES public.merchants(id) ON DELETE CASCADE,
	CONSTRAINT call_backs_user_subscription_id_fkey FOREIGN KEY (user_subscription_id) REFERENCES public.user_subscriptions(id) ON DELETE CASCADE,
	CONSTRAINT check_object_id CHECK (((payment_intent_id IS NULL) AND (user_subscription_id IS NOT NULL)) OR (payment_intent_id IS NOT NULL))
);

CREATE INDEX idx_call_backs_merchant_id ON public.call_backs (merchant_id);
