CREATE TABLE bill_shares (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	payer_id STRING(255) NOT NULL,
	note TEXT NULL,
	payment_intent_id UUID NULL,
	share_type bill_share_type NOT NULL DEFAULT 'EQUAL'::bill_share_type,
	status bill_share_status NOT NULL DEFAULT 'ACTIVE'::bill_share_status,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()::TIMESTAMPTZ,
	deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_bill_shares_payer_id ON bill_shares (payer_id);
CREATE INDEX idx_bill_shares_status ON bill_shares (status);
CREATE INDEX idx_bill_shares_created_at ON bill_shares (created_at);
CREATE INDEX idx_bill_shares_deleted_at ON bill_shares (deleted_at) WHERE deleted_at IS NULL;
