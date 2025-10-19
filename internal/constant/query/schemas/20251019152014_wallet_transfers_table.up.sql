CREATE TABLE public.wallet_transfers (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	from_merchant_id UUID NOT NULL,
	to_merchant_id UUID NOT NULL,
	amount DECIMAL NOT NULL,
	amount_type public.amount_type NOT NULL,
	transaction_id UUID NULL,
	description VARCHAR(255) NULL,
	actual_transfer_amount DECIMAL NOT NULL,
	status public.status NOT NULL DEFAULT 'PENDING'::public.status,
	created_at TIMESTAMP NOT NULL DEFAULT now()::TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT now()::TIMESTAMP,
	reference_key VARCHAR NOT NULL,
	CONSTRAINT wallet_transfers_from_merchant_id_fkey FOREIGN KEY (from_merchant_id) REFERENCES public.merchants(id) ON DELETE CASCADE,
	CONSTRAINT wallet_transfers_to_merchant_id_fkey FOREIGN KEY (to_merchant_id) REFERENCES public.merchants(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX idx_wallet_transfers_reference_key ON public.wallet_transfers (reference_key);
CREATE UNIQUE INDEX idx_wallet_transfers_transaction_id ON public.wallet_transfers (transaction_id);
CREATE INDEX idx_wallet_transfers_from_merchant ON public.wallet_transfers (from_merchant_id);
CREATE INDEX idx_wallet_transfers_to_merchant ON public.wallet_transfers (to_merchant_id);
CREATE INDEX idx_wallet_transfers_status ON public.wallet_transfers (status);
CREATE INDEX idx_wallet_transfers_created_at ON public.wallet_transfers (created_at);
