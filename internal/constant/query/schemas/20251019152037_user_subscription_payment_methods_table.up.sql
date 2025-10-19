CREATE TABLE public.user_subscription_payment_methods (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	user_subscription_id UUID NOT NULL,
	payment_method_id UUID NOT NULL,
	status public.subscription_status NOT NULL DEFAULT 'PENDING'::public.subscription_status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	reason_failed VARCHAR NULL,
	total_cycles_paid BIGINT NULL,
	failed_attempts INT NULL DEFAULT 0::INT8,
	last_failed_at TIMESTAMPTZ NULL,
	next_retry_at TIMESTAMPTZ NULL,
	CONSTRAINT user_subscription_payment_methods_user_subscription_id_fkey FOREIGN KEY (user_subscription_id) REFERENCES public.user_subscriptions(id) ON DELETE CASCADE,
	CONSTRAINT user_subscription_payment_methods_payment_method_id_fkey FOREIGN KEY (payment_method_id) REFERENCES public.payment_methods(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX unique_active_subscription ON public.user_subscription_payment_methods (user_subscription_id) WHERE status = 'ACTIVE'::public.subscription_status;
CREATE INDEX idx_uspm_subscription_payment ON public.user_subscription_payment_methods (user_subscription_id ASC, payment_method_id);
CREATE INDEX idx_uspmt_user_sub_id ON public.user_subscription_payment_methods (user_subscription_id);
CREATE INDEX idx_uspmt_payment_method_id ON public.user_subscription_payment_methods (payment_method_id);
