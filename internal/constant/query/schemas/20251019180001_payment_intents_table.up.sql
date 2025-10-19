CREATE TABLE public.payment_intents (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	third_party_payment_id TEXT NULL,
	payment_type TEXT NOT NULL,
	amount DECIMAL NOT NULL,
	reason_failed TEXT NULL,
	currency_id UUID NOT NULL,
	callback_url TEXT NULL,
	return_url TEXT NULL,
	branch_id UUID NULL,
	description TEXT NULL,
	extra JSON NULL,
	status public.payment_status NOT NULL DEFAULT 'PENDING'::public.payment_status,
	split_bill public.status_bool NOT NULL DEFAULT 'NO'::public.status_bool,
	bill_ref_no TEXT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	expire_at TIMESTAMPTZ NULL,
	user_subscription_method_id UUID NULL,
	customer_id UUID NULL,
	merchant_id UUID NULL,
	discount_id UUID NULL,
	config_version INT NULL,
	provider_cut DECIMAL NULL,
	payment_method_list UUID[] NULL,
	wallet_id UUID NULL,
	channel public.payment_channel NULL DEFAULT 'WEB'::public.payment_channel,
	payment_link_id UUID NULL,
	payer_user_id TEXT NULL,
	participant_user_id TEXT NULL,
	bill_share_id UUID NULL,
	participant_id UUID NULL,
	provider_trans_id TEXT NULL,
	payment_method_id UUID NULL,
	trans_time TEXT NULL,
	acc_transaction_id UUID NULL,
	payment_request_id UUID NULL,
	CONSTRAINT payment_intents_branch_id_fkey FOREIGN KEY (branch_id) REFERENCES public.branches(id) ON DELETE CASCADE,
	CONSTRAINT payment_intents_user_subscription_method FOREIGN KEY (user_subscription_method_id) REFERENCES public.user_subscription_payment_methods(id) ON DELETE CASCADE,
	CONSTRAINT fk_payment_intent_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) ON DELETE CASCADE,
	CONSTRAINT payment_intents_merchant_id FOREIGN KEY (merchant_id) REFERENCES public.merchants(id) ON DELETE CASCADE,
	CONSTRAINT payment_intents_currency_id_fkey FOREIGN KEY (currency_id) REFERENCES public.currencies(id) ON DELETE CASCADE,
	CONSTRAINT payment_intents_discount FOREIGN KEY (discount_id) REFERENCES public.discounts(id),
	CONSTRAINT payment_intents_wallet FOREIGN KEY (wallet_id) REFERENCES public.wallets(id) ON DELETE CASCADE,
	CONSTRAINT payment_intents_payment_link_id_fkey FOREIGN KEY (payment_link_id) REFERENCES public.payment_links(id) ON DELETE SET NULL,
	CONSTRAINT fk_payment_intents_payer_user_id FOREIGN KEY (payer_user_id) REFERENCES public.users(sso_id) ON DELETE CASCADE,
	CONSTRAINT fk_payment_intents_participant_user_id FOREIGN KEY (participant_user_id) REFERENCES public.users(sso_id) ON DELETE CASCADE,
	CONSTRAINT fk_payment_intents_bill_share_id FOREIGN KEY (bill_share_id) REFERENCES public.bill_shares(id) ON DELETE SET NULL,
	CONSTRAINT fk_payment_intents_participant_id FOREIGN KEY (participant_id) REFERENCES public.bill_share_participants(id) ON DELETE SET NULL,
	CONSTRAINT payment_intents_payment_method_id_fkey FOREIGN KEY (payment_method_id) REFERENCES public.payment_methods(id) ON DELETE CASCADE,
	CONSTRAINT fk_payment_intents_payment_request_id FOREIGN KEY (payment_request_id) REFERENCES public.payment_requests(id) ON DELETE CASCADE,
	CONSTRAINT chk_payment_type_fields CHECK (((((payment_type = 'P2P'::STRING) AND (payer_user_id IS NOT NULL)) AND (participant_user_id IS NOT NULL)) OR ((payment_type = 'TOPUP'::STRING) AND (payer_user_id IS NOT NULL))) OR (((payment_type NOT IN ('P2P'::STRING, 'TOPUP'::STRING)) AND (merchant_id IS NOT NULL)) AND (customer_id IS NOT NULL))),
	CONSTRAINT chk_payment_request CHECK ((payment_type != 'P2P'::STRING) OR (participant_user_id IS DISTINCT FROM payer_user_id))
);

-- Add indexes
CREATE INDEX idx_payment_intents_merchant_id_not_deleted ON public.payment_intents (merchant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_payment_intents_currency_id ON public.payment_intents (currency_id);
CREATE INDEX idx_payment_intents_wallet_id ON public.payment_intents (wallet_id);
CREATE INDEX payment_intents_customer_id_idx ON public.payment_intents (customer_id);
CREATE INDEX idx_payment_intents_payer_user_id ON public.payment_intents (payer_user_id) WHERE (deleted_at IS NULL) AND (payment_type = 'P2P'::STRING);
CREATE INDEX idx_payment_intents_participant_user_id ON public.payment_intents (participant_user_id) WHERE (deleted_at IS NULL) AND (payment_type = 'P2P'::STRING);
CREATE INDEX idx_payment_intents_bill_share_id ON public.payment_intents (bill_share_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_payment_intents_topup_payer ON public.payment_intents (payer_user_id) WHERE (deleted_at IS NULL) AND (payment_type = 'TOPUP'::STRING);
CREATE UNIQUE INDEX unique_provider_transaction_payment_intents ON public.payment_intents (provider_trans_id ASC, payment_method_id) WHERE (provider_trans_id IS NOT NULL) AND (deleted_at IS NULL);
CREATE INDEX idx_payment_intents_payment_method_id ON public.payment_intents (payment_method_id) WHERE (payment_method_id IS NOT NULL) AND (deleted_at IS NULL);
CREATE INDEX idx_payment_intents_created_at ON public.payment_intents (created_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_payment_intents_active_type_created ON public.payment_intents (payment_type ASC, created_at) WHERE deleted_at IS NULL;
