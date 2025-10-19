CREATE TABLE split_payment_rules (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	payment_intent_id UUID NOT NULL,
	merchant_id UUID NOT NULL,
	split_ratio DECIMAL NOT NULL,
	split_type amount_type NOT NULL,
	status status NOT NULL DEFAULT 'ACTIVE'::status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL,
	CONSTRAINT split_configs_payment_intents_id_constraint FOREIGN KEY (payment_intent_id) REFERENCES payment_intents(id) ON DELETE CASCADE,
	CONSTRAINT split_configs_payment_intents_merchant_id_constraint FOREIGN KEY (merchant_id) REFERENCES merchants(id) ON DELETE CASCADE
);