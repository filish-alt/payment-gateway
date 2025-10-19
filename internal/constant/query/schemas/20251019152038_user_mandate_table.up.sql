CREATE TABLE user_mandate (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	payment_method_id UUID NOT NULL,
	payer_ref_id UUID NOT NULL DEFAULT gen_random_uuid(),
	status subscription_status NOT NULL DEFAULT 'PENDING'::subscription_status,
	payment_provider_mandate_id TEXT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT user_mandate_payment_method_id_fkey FOREIGN KEY (payment_method_id) REFERENCES user_subscription_payment_methods(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX user_mandate_payer_ref_id_key ON user_mandate (payer_ref_id);
