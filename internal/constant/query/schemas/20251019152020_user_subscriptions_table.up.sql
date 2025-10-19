CREATE TABLE public.user_subscriptions (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	customer_id UUID NOT NULL,
	price_id UUID NOT NULL,
	status public.subscription_status NOT NULL DEFAULT 'PENDING'::public.subscription_status,
	last_paid TIMESTAMPTZ NULL,
	next_payment_expected TIMESTAMPTZ NULL,
	total_cycles_paid BIGINT NULL,
	remark TEXT NULL,
	processor_initiated public.status_bool NULL,
	trial_start TIMESTAMPTZ NULL,
	trial_end TIMESTAMPTZ NULL,
	current_period_start TIMESTAMPTZ NULL,
	current_period_end TIMESTAMPTZ NULL,
	cancelled_at TIMESTAMPTZ NULL,
	third_party_id VARCHAR NULL,
	cancel_at_period_end public.status_bool NULL DEFAULT 'NO'::public.status_bool,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	call_back_url VARCHAR NOT NULL,
	return_url VARCHAR NOT NULL,
	extra JSON NULL,
	cancellation_detail JSON NULL,
	discount_id UUID NULL,
	payment_method_list UUID[] NULL,
	CONSTRAINT user_subscriptions_price_id_fkey FOREIGN KEY (price_id) REFERENCES public.prices(id) ON DELETE CASCADE,
	CONSTRAINT user_subscription_discount FOREIGN KEY (discount_id) REFERENCES public.discounts(id) ON DELETE CASCADE,
	CONSTRAINT user_subscriptions_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES public.customers(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX user_subscriptions_unique_customer_price ON public.user_subscriptions (customer_id ASC, price_id) WHERE (status = 'PENDING'::public.subscription_status) OR ((status IN ('ACTIVE'::public.subscription_status, 'PASSDUE'::public.subscription_status)) AND (cancel_at_period_end = 'NO'::public.status_bool));
CREATE INDEX idx_user_subscriptions_customer_id ON public.user_subscriptions (customer_id);
CREATE INDEX idx_user_subscriptions_price_id ON public.user_subscriptions (price_id);
