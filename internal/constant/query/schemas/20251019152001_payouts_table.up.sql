CREATE TABLE public.payouts (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	paid_to UUID NOT NULL,
	amount DECIMAL NOT NULL,
	status public.payment_status NOT NULL DEFAULT 'PROCESSING'::public.payment_status,
	transaction_id UUID NULL,
	provider_trans_id VARCHAR NULL,
	remark VARCHAR NULL,
	reason_failed VARCHAR NULL,
	call_back_url VARCHAR NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT payouts_paid_to_fkey FOREIGN KEY (paid_to) REFERENCES public.merchant_bank_accounts(id) ON DELETE CASCADE NOT VALID
);